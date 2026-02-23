# Scrapy 数据项定义

import scrapy
from itemloaders.processors import TakeFirst, MapCompose, Compose
from scrapy.loader import ItemLoader
import re
from datetime import datetime


class FishingPostItem(scrapy.Item):
    """钓鱼帖子数据项"""
    # 基础信息
    title = scrapy.Field()
    content = scrapy.Field()
    author = scrapy.Field()
    publish_time = scrapy.Field()
    url = scrapy.Field()
    source_site = scrapy.Field()
    
    # 位置信息
    location_name = scrapy.Field()
    latitude = scrapy.Field()
    longitude = scrapy.Field()
    address = scrapy.Field()
    city = scrapy.Field()
    
    # 钓鱼相关信息
    fish_species = scrapy.Field()
    catch_count = scrapy.Field()
    catch_weight = scrapy.Field()
    fishing_method = scrapy.Field()
    bait_info = scrapy.Field()
    equipment_info = scrapy.Field()
    weather_info = scrapy.Field()
    
    # 媒体信息
    image_urls = scrapy.Field()
    images = scrapy.Field()
    video_urls = scrapy.Field()
    
    # 统计信息
    view_count = scrapy.Field()
    reply_count = scrapy.Field()
    like_count = scrapy.Field()
    
    # 技术字段
    crawl_time = scrapy.Field()
    content_hash = scrapy.Field()
    data_quality = scrapy.Field()
    ai_processed = scrapy.Field()


class SpotInfoItem(scrapy.Item):
    """钓点信息数据项"""
    name = scrapy.Field()
    description = scrapy.Field()
    location_name = scrapy.Field()
    latitude = scrapy.Field()
    longitude = scrapy.Field()
    address = scrapy.Field()
    city = scrapy.Field()
    spot_type = scrapy.Field()
    fish_species = scrapy.Field()
    fee_info = scrapy.Field()
    parking_info = scrapy.Field()
    contact_info = scrapy.Field()
    image_urls = scrapy.Field()
    images = scrapy.Field()
    source_url = scrapy.Field()
    source_site = scrapy.Field()
    crawl_time = scrapy.Field()


class TechniqueItem(scrapy.Item):
    """钓鱼技巧数据项"""
    title = scrapy.Field()
    content = scrapy.Field()
    author = scrapy.Field()
    category = scrapy.Field()
    difficulty_level = scrapy.Field()
    fish_species = scrapy.Field()
    season = scrapy.Field()
    equipment_needed = scrapy.Field()
    image_urls = scrapy.Field()
    images = scrapy.Field()
    source_url = scrapy.Field()
    source_site = scrapy.Field()
    publish_time = scrapy.Field()
    crawl_time = scrapy.Field()


def clean_text(text):
    """清理文本内容"""
    if not text:
        return ''
    # 移除多余空白字符
    text = re.sub(r'\s+', ' ', text.strip())
    # 移除HTML标签
    text = re.sub(r'<[^>]+>', '', text)
    return text


def extract_numbers(text):
    """从文本中提取数字"""
    if not text:
        return None
    numbers = re.findall(r'\d+\.?\d*', text)
    return float(numbers[0]) if numbers else None


def parse_datetime(text):
    """解析时间字符串"""
    if not text:
        return None
    try:
        # 尝试多种时间格式
        formats = [
            '%Y-%m-%d %H:%M:%S',
            '%Y-%m-%d %H:%M',
            '%Y-%m-%d',
            '%Y年%m月%d日 %H:%M',
            '%Y年%m月%d日',
            '%m-%d %H:%M',
            '%m月%d日 %H:%M',
            '%m月%d日',
        ]
        
        for fmt in formats:
            try:
                return datetime.strptime(text.strip(), fmt)
            except ValueError:
                continue
        
        # 处理相对时间
        if '分钟前' in text:
            minutes = int(re.search(r'(\d+)分钟前', text).group(1))
            return datetime.now() - timedelta(minutes=minutes)
        elif '小时前' in text:
            hours = int(re.search(r'(\d+)小时前', text).group(1))
            return datetime.now() - timedelta(hours=hours)
        elif '天前' in text:
            days = int(re.search(r'(\d+)天前', text).group(1))
            return datetime.now() - timedelta(days=days)
            
    except Exception:
        pass
    
    return None


class FishingPostLoader(ItemLoader):
    """钓鱼帖子数据加载器"""
    default_item_class = FishingPostItem
    default_output_processor = TakeFirst()
    
    title_in = MapCompose(clean_text)
    content_in = MapCompose(clean_text)
    author_in = MapCompose(clean_text)
    location_name_in = MapCompose(clean_text)
    address_in = MapCompose(clean_text)
    city_in = MapCompose(clean_text)
    
    publish_time_in = MapCompose(parse_datetime)
    view_count_in = MapCompose(extract_numbers)
    reply_count_in = MapCompose(extract_numbers)
    like_count_in = MapCompose(extract_numbers)
    catch_count_in = MapCompose(extract_numbers)
    catch_weight_in = MapCompose(extract_numbers)
    
    # 处理列表字段
    fish_species_out = Compose(lambda x: [item.strip() for item in x if item.strip()])
    image_urls_out = Compose(lambda x: [item.strip() for item in x if item.strip()])
    video_urls_out = Compose(lambda x: [item.strip() for item in x if item.strip()])


class SpotInfoLoader(ItemLoader):
    """钓点信息数据加载器"""
    default_item_class = SpotInfoItem
    default_output_processor = TakeFirst()
    
    name_in = MapCompose(clean_text)
    description_in = MapCompose(clean_text)
    location_name_in = MapCompose(clean_text)
    address_in = MapCompose(clean_text)
    city_in = MapCompose(clean_text)
    fee_info_in = MapCompose(clean_text)
    parking_info_in = MapCompose(clean_text)
    contact_info_in = MapCompose(clean_text)
    
    latitude_in = MapCompose(extract_numbers)
    longitude_in = MapCompose(extract_numbers)
    
    fish_species_out = Compose(lambda x: [item.strip() for item in x if item.strip()])
    image_urls_out = Compose(lambda x: [item.strip() for item in x if item.strip()])


class TechniqueLoader(ItemLoader):
    """技巧数据加载器"""
    default_item_class = TechniqueItem
    default_output_processor = TakeFirst()
    
    title_in = MapCompose(clean_text)
    content_in = MapCompose(clean_text)
    author_in = MapCompose(clean_text)
    category_in = MapCompose(clean_text)
    difficulty_level_in = MapCompose(clean_text)
    season_in = MapCompose(clean_text)
    
    publish_time_in = MapCompose(parse_datetime)
    
    fish_species_out = Compose(lambda x: [item.strip() for item in x if item.strip()])
    equipment_needed_out = Compose(lambda x: [item.strip() for item in x if item.strip()])
    image_urls_out = Compose(lambda x: [item.strip() for item in x if item.strip()])