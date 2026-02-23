# Scrapy 数据处理管道

import os
import hashlib
import json
import logging
from datetime import datetime
from urllib.parse import urljoin, urlparse
import requests
from scrapy.pipelines.images import ImagesPipeline
from scrapy import signals
from scrapy.exceptions import DropItem
import redis
import psycopg2
from psycopg2.extras import RealDictCursor
import celery
from miyu_crawler.items import FishingPostItem, SpotInfoItem, TechniqueItem


logger = logging.getLogger(__name__)


class ValidationPipeline:
    """数据验证管道"""
    
    def process_item(self, item, spider):
        """验证必要字段"""
        if isinstance(item, FishingPostItem):
            required_fields = ['title', 'content', 'url', 'source_site']
        elif isinstance(item, SpotInfoItem):
            required_fields = ['name', 'source_url', 'source_site']
        else:
            required_fields = ['title', 'content']
        
        for field in required_fields:
            if not item.get(field):
                logger.warning(f"Missing required field: {field} in {item}")
                raise DropItem(f"Missing {field}")
        
        # 内容长度验证
        if item.get('title') and len(item['title']) > 200:
            item['title'] = item['title'][:200]
        
        if item.get('content') and len(item['content']) > 50000:
            item['content'] = item['content'][:50000]
        
        return item


class DuplicationsPipeline:
    """去重管道"""
    
    def __init__(self, redis_url):
        self.redis_url = redis_url
        self.redis_client = None
    
    @classmethod
    def from_crawler(cls, crawler):
        return cls(
            redis_url=crawler.settings.get('REDIS_URL', 'redis://localhost:6379/1')
        )
    
    def open_spider(self, spider):
        """爬虫开启时连接Redis"""
        try:
            self.redis_client = redis.from_url(self.redis_url)
            self.redis_client.ping()
            logger.info("Connected to Redis for deduplication")
        except Exception as e:
            logger.error(f"Failed to connect to Redis: {e}")
            self.redis_client = None
    
    def close_spider(self, spider):
        """爬虫关闭时断开Redis连接"""
        if self.redis_client:
            self.redis_client.close()
    
    def process_item(self, item, spider):
        """检查重复项"""
        if not self.redis_client:
            return item
        
        # 生成去重键
        if isinstance(item, FishingPostItem):
            dedup_key = f"post:{item.get('content_hash', '')}"
        elif isinstance(item, SpotInfoItem):
            dedup_key = f"spot:{item.get('name', '')}:{item.get('address', '')}"
        else:
            dedup_key = f"item:{item.get('title', '')}"
        
        dedup_key = hashlib.md5(dedup_key.encode()).hexdigest()
        
        # 检查是否已存在
        if self.redis_client.exists(f"crawled:{dedup_key}"):
            logger.info(f"Duplicate item dropped: {dedup_key}")
            raise DropItem("Duplicate item")
        
        # 标记为已爬取，设置过期时间（30天）
        self.redis_client.setex(f"crawled:{dedup_key}", 30 * 24 * 3600, "1")
        
        return item


class ImagePipeline(ImagesPipeline):
    """图片下载管道"""
    
    def get_media_requests(self, item, info):
        """下载图片请求"""
        urls = item.get('image_urls', [])
        for url in urls:
            yield scrapy.Request(url, meta={'item': item})
    
    def item_completed(self, results, item, info):
        """处理下载完成的图片"""
        if isinstance(item, (FishingPostItem, SpotInfoItem, TechniqueItem)):
            image_paths = [x['path'] for ok, x in results if ok]
            item['images'] = image_paths
        return item
    
    def file_path(self, request, response=None, info=None, *, item=None):
        """生成文件路径"""
        url = request.url
        parsed_url = urlparse(url)
        filename = os.path.basename(parsed_url.path) or 'image'
        
        # 添加时间戳避免重名
        timestamp = datetime.now().strftime('%Y%m%d_%H%M%S')
        name, ext = os.path.splitext(filename)
        filename = f"{name}_{timestamp}{ext}"
        
        # 按来源分类存储
        source_site = getattr(item, 'source_site', 'unknown') if item else 'unknown'
        return f"{source_site}/{filename}"


class DataCleaningPipeline:
    """数据清洗管道"""
    
    def process_item(self, item, spider):
        """清洗数据"""
        if isinstance(item, FishingPostItem):
            # 清理鱼种信息
            if item.get('fish_species'):
                fish_species = []
                for species in item['fish_species']:
                    species = species.strip()
                    if species and species not in fish_species:
                        fish_species.append(species)
                item['fish_species'] = fish_species
            
            # 标准化数值字段
            numeric_fields = ['catch_count', 'catch_weight', 'view_count', 'reply_count', 'like_count']
            for field in numeric_fields:
                if item.get(field) is not None:
                    try:
                        item[field] = float(item[field])
                        if field in ['catch_count', 'view_count', 'reply_count', 'like_count']:
                            item[field] = int(item[field])
                    except (ValueError, TypeError):
                        item[field] = None
        
        elif isinstance(item, SpotInfoItem):
            # 标准化坐标
            if item.get('latitude'):
                try:
                    item['latitude'] = float(item['latitude'])
                except (ValueError, TypeError):
                    item['latitude'] = None
            
            if item.get('longitude'):
                try:
                    item['longitude'] = float(item['longitude'])
                except (ValueError, TypeError):
                    item['longitude'] = None
        
        return item


class DatabasePipeline:
    """数据库存储管道"""
    
    def __init__(self, database_url):
        self.database_url = database_url
        self.connection = None
    
    @classmethod
    def from_crawler(cls, crawler):
        return cls(
            database_url=crawler.settings.get('DATABASE_URL')
        )
    
    def open_spider(self, spider):
        """连接数据库"""
        try:
            self.connection = psycopg2.connect(self.database_url)
            logger.info("Connected to database")
        except Exception as e:
            logger.error(f"Failed to connect to database: {e}")
            self.connection = None
    
    def close_spider(self, spider):
        """关闭数据库连接"""
        if self.connection:
            self.connection.close()
    
    def process_item(self, item, spider):
        """保存到数据库"""
        if not self.connection:
            return item
        
        try:
            with self.connection.cursor(cursor_factory=RealDictCursor) as cursor:
                if isinstance(item, FishingPostItem):
                    self._save_fishing_post(cursor, item)
                elif isinstance(item, SpotInfoItem):
                    self._save_spot_info(cursor, item)
                
                self.connection.commit()
                logger.info(f"Saved item to database: {type(item).__name__}")
        
        except Exception as e:
            self.connection.rollback()
            logger.error(f"Failed to save item to database: {e}")
            raise DropItem(f"Error inserting item: {e}")
        
        return item
    
    def _save_fishing_post(self, cursor, item):
        """保存钓鱼帖子"""
        # 首先检查是否已存在
        cursor.execute(
            "SELECT id FROM crawled_data WHERE content_hash = %s",
            (item.get('content_hash'),)
        )
        
        if cursor.fetchone():
            logger.info("Post already exists, skipping...")
            return
        
        # 插入新记录
        insert_sql = """
        INSERT INTO crawled_data (
            title, content, author_name, source_url, source_site, 
            publish_time, crawl_time, content_hash, raw_data, 
            data_type, process_status
        ) VALUES (
            %(title)s, %(content)s, %(author)s, %(url)s, %(source_site)s,
            %(publish_time)s, %(crawl_time)s, %(content_hash)s, %(raw_data)s,
            'FISHING_POST', 'PENDING'
        )
        """
        
        cursor.execute(insert_sql, {
            'title': item.get('title'),
            'content': item.get('content'),
            'author': item.get('author'),
            'url': item.get('url'),
            'source_site': item.get('source_site'),
            'publish_time': item.get('publish_time'),
            'crawl_time': item.get('crawl_time'),
            'content_hash': item.get('content_hash'),
            'raw_data': json.dumps(dict(item), ensure_ascii=False, default=str)
        })
    
    def _save_spot_info(self, cursor, item):
        """保存钓点信息"""
        insert_sql = """
        INSERT INTO crawled_data (
            title, content, source_url, source_site, crawl_time, 
            raw_data, data_type, process_status
        ) VALUES (
            %(name)s, %(description)s, %(source_url)s, %(source_site)s, %(crawl_time)s,
            %(raw_data)s, 'SPOT_INFO', 'PENDING'
        )
        """
        
        cursor.execute(insert_sql, {
            'name': item.get('name'),
            'description': item.get('description'),
            'source_url': item.get('source_url'),
            'source_site': item.get('source_site'),
            'crawl_time': item.get('crawl_time'),
            'raw_data': json.dumps(dict(item), ensure_ascii=False, default=str)
        })


class CeleryPipeline:
    """Celery 异步处理管道"""
    
    def __init__(self, broker_url):
        self.broker_url = broker_url
        self.celery_app = None
    
    @classmethod
    def from_crawler(cls, crawler):
        return cls(
            broker_url=crawler.settings.get('CELERY_BROKER_URL')
        )
    
    def open_spider(self, spider):
        """初始化 Celery"""
        try:
            self.celery_app = celery.Celery('miyu_crawler')
            self.celery_app.conf.broker_url = self.broker_url
            logger.info("Celery initialized")
        except Exception as e:
            logger.error(f"Failed to initialize Celery: {e}")
    
    def process_item(self, item, spider):
        """发送异步任务"""
        if not self.celery_app:
            return item
        
        try:
            if isinstance(item, FishingPostItem):
                # 发送 AI 处理任务
                self.celery_app.send_task(
                    'ai_pipeline.process_fishing_post',
                    args=[dict(item)],
                    queue='ai_processing'
                )
                logger.info(f"Sent fishing post to AI processing: {item.get('title')}")
            
            elif isinstance(item, SpotInfoItem):
                # 发送地理编码任务
                self.celery_app.send_task(
                    'geo_pipeline.geocode_spot',
                    args=[dict(item)],
                    queue='geo_processing'
                )
                logger.info(f"Sent spot to geocoding: {item.get('name')}")
        
        except Exception as e:
            logger.error(f"Failed to send Celery task: {e}")
        
        return item


class JsonWriterPipeline:
    """JSON 文件写入管道（备份用）"""
    
    def __init__(self):
        self.file = None
    
    def open_spider(self, spider):
        """打开文件"""
        timestamp = datetime.now().strftime('%Y%m%d_%H%M%S')
        filename = f"crawled_data_{spider.name}_{timestamp}.jsonl"
        self.file = open(filename, 'w', encoding='utf-8')
    
    def close_spider(self, spider):
        """关闭文件"""
        if self.file:
            self.file.close()
    
    def process_item(self, item, spider):
        """写入 JSON"""
        if self.file:
            line = json.dumps(dict(item), ensure_ascii=False, default=str) + '\n'
            self.file.write(line)
            self.file.flush()
        return item


class StatsPipeline:
    """统计管道"""
    
    def __init__(self):
        self.stats = {
            'total_items': 0,
            'fishing_posts': 0,
            'spot_infos': 0,
            'techniques': 0,
            'images_downloaded': 0,
            'duplicates_dropped': 0,
            'errors': 0
        }
    
    def process_item(self, item, spider):
        """更新统计"""
        self.stats['total_items'] += 1
        
        if isinstance(item, FishingPostItem):
            self.stats['fishing_posts'] += 1
        elif isinstance(item, SpotInfoItem):
            self.stats['spot_infos'] += 1
        elif isinstance(item, TechniqueItem):
            self.stats['techniques'] += 1
        
        if item.get('images'):
            self.stats['images_downloaded'] += len(item['images'])
        
        return item
    
    def close_spider(self, spider):
        """输出统计信息"""
        logger.info("Crawling statistics:")
        for key, value in self.stats.items():
            logger.info(f"  {key}: {value}")
        
        # 保存统计到文件
        timestamp = datetime.now().strftime('%Y%m%d_%H%M%S')
        stats_file = f"crawl_stats_{spider.name}_{timestamp}.json"
        with open(stats_file, 'w', encoding='utf-8') as f:
            json.dump(self.stats, f, ensure_ascii=False, indent=2)