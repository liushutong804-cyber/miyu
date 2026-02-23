# 钓鱼论坛爬虫示例

import scrapy
from urllib.parse import urljoin
import hashlib
from datetime import datetime
from miyu_crawler.items import FishingPostItem, FishingPostLoader, SpotInfoItem, SpotInfoLoader


class FishingForumSpider(scrapy.Spider):
    """钓鱼论坛爬虫基类"""
    name = 'fishing_forum'
    allowed_domains = []
    start_urls = []
    
    custom_settings = {
        'DOWNLOAD_DELAY': 2,
        'CONCURRENT_REQUESTS_PER_DOMAIN': 1,
    }
    
    def __init__(self, *args, **kwargs):
        super().__init__(*args, **kwargs)
        self.crawled_urls = set()
    
    def parse(self, response):
        """解析入口页面"""
        raise NotImplementedError("子类必须实现 parse 方法")
    
    def parse_post(self, response):
        """解析帖子详情"""
        raise NotImplementedError("子类必须实现 parse_post 方法")
    
    def extract_images(self, response):
        """提取图片URL"""
        image_urls = []
        # CSS选择器提取图片
        img_selectors = [
            'img::attr(src)',
            '.content img::attr(src)',
            '.post-content img::attr(src)',
            '[id*="post"] img::attr(src)',
        ]
        
        for selector in img_selectors:
            urls = response.css(selector).getall()
            for url in urls:
                if url and not url.startswith('data:'):
                    absolute_url = urljoin(response.url, url)
                    image_urls.append(absolute_url)
        
        return list(set(image_urls))  # 去重
    
    def generate_content_hash(self, content):
        """生成内容哈希"""
        if not content:
            return ''
        return hashlib.md5(content.encode('utf-8')).hexdigest()


class FishcnSpider(FishingForumSpider):
    """中国钓鱼网爬虫"""
    name = 'fishcn'
    allowed_domains = ['bbs.fishcn.com']
    start_urls = [
        'https://bbs.fishcn.com/forum-2-1.html',  # 钓鱼技巧
        'https://bbs.fishcn.com/forum-6-1.html',  # 钓场信息
        'https://bbs.fishcn.com/forum-35-1.html', # 渔获展示
    ]
    
    def parse(self, response):
        """解析论坛首页"""
        # 提取帖子链接
        post_links = response.css('.s.xst::attr(href)').getall()
        
        for link in post_links:
            if link and link not in self.crawled_urls:
                self.crawled_urls.add(link)
                absolute_url = urljoin(response.url, link)
                yield response.follow(absolute_url, callback=self.parse_post)
        
        # 翻页
        next_page = response.css('.nxt::attr(href)').get()
        if next_page:
            yield response.follow(next_page, callback=self.parse)
    
    def parse_post(self, response):
        """解析帖子详情"""
        loader = FishingPostLoader(response=response)
        
        # 基础信息
        loader.add_css('title', '.ts .xs2 a::text')
        loader.add_css('content', '.t_f')
        loader.add_css('author', '.authi .xw1::text')
        loader.add_css('publish_time', '.authi em span::text')
        loader.add_value('url', response.url)
        loader.add_value('source_site', 'fishcn.com')
        
        # 统计信息
        loader.add_css('view_count', '.hm em::text')
        loader.add_css('reply_count', '.hm strong::text')
        
        # 图片
        image_urls = self.extract_images(response)
        loader.add_value('image_urls', image_urls)
        
        # 技术字段
        loader.add_value('crawl_time', datetime.now())
        content = response.css('.t_f').get('')
        loader.add_value('content_hash', self.generate_content_hash(content))
        loader.add_value('ai_processed', False)
        
        item = loader.load_item()
        yield item


class DiaoyurSpider(FishingForumSpider):
    """钓鱼人网爬虫"""
    name = 'diaoyur'
    allowed_domains = ['www.diaoyur.com']
    start_urls = [
        'https://www.diaoyur.com/forum-fishing-1.html',
        'https://www.diaoyur.com/forum-technique-1.html',
    ]
    
    def parse(self, response):
        """解析论坛列表页"""
        # 提取帖子链接
        post_links = response.css('.subject a::attr(href)').getall()
        
        for link in post_links:
            if link and link not in self.crawled_urls:
                self.crawled_urls.add(link)
                absolute_url = urljoin(response.url, link)
                yield response.follow(absolute_url, callback=self.parse_post)
        
        # 翻页
        next_page = response.css('.pagination .next::attr(href)').get()
        if next_page:
            yield response.follow(next_page, callback=self.parse)
    
    def parse_post(self, response):
        """解析帖子详情"""
        loader = FishingPostLoader(response=response)
        
        # 基础信息
        loader.add_css('title', '.article-title::text')
        loader.add_css('content', '.article-content')
        loader.add_css('author', '.author-name::text')
        loader.add_css('publish_time', '.publish-time::text')
        loader.add_value('url', response.url)
        loader.add_value('source_site', 'diaoyur.com')
        
        # 图片
        image_urls = self.extract_images(response)
        loader.add_value('image_urls', image_urls)
        
        # 技术字段
        loader.add_value('crawl_time', datetime.now())
        content = response.css('.article-content').get('')
        loader.add_value('content_hash', self.generate_content_hash(content))
        loader.add_value('ai_processed', False)
        
        item = loader.load_item()
        yield item


class SpotInfoSpider(scrapy.Spider):
    """钓点信息爬虫"""
    name = 'spot_info'
    start_urls = [
        'https://example.com/fishing-spots',  # 示例URL
    ]
    
    def parse(self, response):
        """解析钓点列表"""
        spot_links = response.css('.spot-item a::attr(href)').getall()
        
        for link in spot_links:
            yield response.follow(link, callback=self.parse_spot_detail)
    
    def parse_spot_detail(self, response):
        """解析钓点详情"""
        loader = SpotInfoLoader(response=response)
        
        # 基础信息
        loader.add_css('name', '.spot-name::text')
        loader.add_css('description', '.spot-description::text')
        loader.add_css('address', '.spot-address::text')
        loader.add_css('city', '.spot-city::text')
        
        # 位置信息
        loader.add_css('latitude', '[data-lat]::attr(data-lat)')
        loader.add_css('longitude', '[data-lng]::attr(data-lng)')
        
        # 其他信息
        loader.add_css('spot_type', '.spot-type::text')
        loader.add_css('fish_species', '.fish-species .item::text')
        loader.add_css('fee_info', '.fee-info::text')
        loader.add_css('parking_info', '.parking-info::text')
        loader.add_css('contact_info', '.contact-info::text')
        
        # 图片
        image_urls = response.css('.spot-images img::attr(src)').getall()
        loader.add_value('image_urls', [urljoin(response.url, url) for url in image_urls])
        
        # 元信息
        loader.add_value('source_url', response.url)
        loader.add_value('source_site', response.urljoin('/').split('/')[2])
        loader.add_value('crawl_time', datetime.now())
        
        yield loader.load_item()


class MockSpider(scrapy.Spider):
    """模拟数据爬虫，用于测试"""
    name = 'mock_spider'
    
    def start_requests(self):
        """生成模拟数据"""
        mock_posts = [
            {
                'title': '东湖钓鲫鱼技巧分享',
                'content': '今天在东湖钓了一天，收获不错。分享一些技巧：1. 选择向阳背风的位置 2. 使用蚯蚓作饵 3. 钓深一点效果更好',
                'author': 'fishing_master',
                'location_name': '东湖',
                'fish_species': ['鲫鱼'],
                'catch_count': 8,
                'catch_weight': 2.5,
            },
            {
                'title': '汉江夜钓心得',
                'content': '夜钓汉江，主要钓鲤鱼和草鱼。夜晚水温适宜，鱼儿活跃。记得带好装备和照明。',
                'author': 'night_fisher',
                'location_name': '汉江',
                'fish_species': ['鲤鱼', '草鱼'],
                'catch_count': 3,
                'catch_weight': 5.2,
            }
        ]
        
        for i, post_data in enumerate(mock_posts):
            item = FishingPostItem()
            for key, value in post_data.items():
                item[key] = value
            
            item['url'] = f'http://mock.com/post/{i}'
            item['source_site'] = 'mock.com'
            item['crawl_time'] = datetime.now()
            item['content_hash'] = self.generate_content_hash(post_data.get('content', ''))
            item['ai_processed'] = False
            
            yield item
    
    def generate_content_hash(self, content):
        """生成内容哈希"""
        if not content:
            return ''
        return hashlib.md5(content.encode('utf-8')).hexdigest()