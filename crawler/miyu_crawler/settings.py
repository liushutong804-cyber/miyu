# Scrapy settings for miyu_crawler project

import os
from dotenv import load_dotenv

# 加载环境变量
load_dotenv()

BOT_NAME = 'miyu_crawler'

SPIDER_MODULES = ['miyu_crawler.spiders']
NEWSPIDER_MODULE = 'miyu_crawler.spiders'

# 遵守 robots.txt
ROBOTSTXT_OBEY = True

# 并发设置
CONCURRENT_REQUESTS = 16
CONCURRENT_REQUESTS_PER_DOMAIN = 8

# 下载延迟
DOWNLOAD_DELAY = 1
RANDOMIZE_DOWNLOAD_DELAY = 0.5 * DOWNLOAD_DELAY
CONCURRENT_REQUESTS_PER_IP = 1

# AutoThrottle 自动调速
AUTOTHROTTLE_ENABLED = True
AUTOTHROTTLE_START_DELAY = 1
AUTOTHROTTLE_MAX_DELAY = 60
AUTOTHROTTLE_TARGET_CONCURRENCY = 1.0
AUTOTHROTTLE_DEBUG = False

# HTTP 缓存
HTTPCACHE_ENABLED = True
HTTPCACHE_EXPIRATION_SECS = 3600
HTTPCACHE_DIR = 'httpcache'
HTTPCACHE_IGNORE_HTTP_CODES = [503, 504, 505, 500, 400, 403, 404]

# User-Agent
USER_AGENT = 'miyu_crawler (+http://www.miyu-fishing.com)'

# 中间件
DOWNLOADER_MIDDLEWARES = {
    'scrapy.downloadermiddlewares.useragent.UserAgentMiddleware': None,
    'miyu_crawler.middlewares.RotateUserAgentMiddleware': 400,
    'scrapy.downloadermiddlewares.retry.RetryMiddleware': 90,
    'miyu_crawler.middlewares.ProxyMiddleware': 100,
}

SPIDER_MIDDLEWARES = {
    'miyu_crawler.middlewares.DuplicateFilterMiddleware': 543,
}

# 管道
ITEM_PIPELINES = {
    'miyu_crawler.pipelines.ValidationPipeline': 300,
    'miyu_crawler.pipelines.DuplicationsPipeline': 400,
    'miyu_crawler.pipelines.ImagePipeline': 500,
    'miyu_crawler.pipelines.DatabasePipeline': 600,
    'miyu_crawler.pipelines.CeleryPipeline': 700,
}

# 图片下载
IMAGES_STORE = os.getenv('IMAGES_STORE', './images')
IMAGES_URLS_FIELD = 'image_urls'
IMAGES_RESULT_FIELD = 'images'

# 请求指纹
REQUEST_FINGERPRINTER_IMPLEMENTATION = '2.7'

# Twisted 反应器
TWISTED_REACTOR = 'twisted.internet.asyncioreactor.AsyncioSelectorReactor'

# 数据库配置
DATABASE_URL = os.getenv('DATABASE_URL', 'postgresql://postgres:password@localhost:5432/miyu')

# Redis 配置
REDIS_URL = os.getenv('REDIS_URL', 'redis://localhost:6379/1')

# Celery 配置
CELERY_BROKER_URL = os.getenv('CELERY_BROKER_URL', 'redis://localhost:6379/2')

# 日志配置
LOG_LEVEL = os.getenv('LOG_LEVEL', 'INFO')
LOG_FILE = 'scrapy.log'
LOG_ENCODING = 'utf-8'

# 统计收集
STATS_CLASS = 'scrapy.statscollectors.MemoryStatsCollector'

# 扩展
EXTENSIONS = {
    'scrapy.extensions.telnet.TelnetConsole': None,
    'scrapy.extensions.statsmailer.StatsMailer': 500,
}

# Feed 导出
FEEDS = {
    'items.json': {
        'format': 'json',
        'encoding': 'utf8',
        'store_empty': False,
        'item_classes': ['miyu_crawler.items.FishingPostItem'],
    },
}

# 重试配置
RETRY_TIMES = 3
RETRY_HTTP_CODES = [500, 502, 503, 504, 408, 429]

# DNS 超时
DNSCACHE_ENABLED = True
DNS_TIMEOUT = 60

# 下载超时
DOWNLOAD_TIMEOUT = 30

# Cookie 配置
COOKIES_ENABLED = True
COOKIES_DEBUG = False

# Referer 策略
REFERER_ENABLED = True

# 压缩
COMPRESSION_ENABLED = True

# 自定义设置
CUSTOM_SETTINGS = {
    'USER_AGENTS': [
        'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36',
        'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/14.1.1 Safari/605.1.15',
        'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36',
    ],
    'PROXIES': [
        # 代理列表，如果需要的话
    ],
    'TARGET_SITES': [
        'bbs.fishcn.com',      # 中国钓鱼网
        'www.diaoyur.com',     # 钓鱼人网
        'bbs.fishcn.com',      # 钓友之家
        'www.diaoyula.com',    # 钓鱼啦
    ]
}

# 邮件设置（用于错误报告）
MAIL_FROM = os.getenv('MAIL_FROM')
MAIL_HOST = os.getenv('MAIL_HOST')
MAIL_PORT = int(os.getenv('MAIL_PORT', 587))
MAIL_USER = os.getenv('MAIL_USER')
MAIL_PASS = os.getenv('MAIL_PASS')
MAIL_TLS = True

# 监控设置
TELNETCONSOLE_ENABLED = False
WEBSERVICE_ENABLED = False

# 内存使用限制
MEMUSAGE_ENABLED = True
MEMUSAGE_LIMIT_MB = 2048
MEMUSAGE_WARNING_MB = 1536

# 自定义命令
COMMANDS_MODULE = 'miyu_crawler.commands'