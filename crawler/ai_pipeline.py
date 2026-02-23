#!/usr/bin/env python3
# -*- coding: utf-8 -*-

"""
Miyu AI 数据处理管道
使用 DeepSeek API 解析爬取的钓鱼数据，提取结构化信息
"""

import os
import json
import re
import logging
from datetime import datetime
from typing import Dict, List, Optional, Any
from dataclasses import dataclass
from dotenv import load_dotenv
import requests
import time
import asyncio
import psycopg2
from psycopg2.extras import RealDictCursor
import celery
from celery import Celery

# 加载环境变量
load_dotenv()

# 配置日志
logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)

# Celery 应用
celery_app = Celery('ai_pipeline')
celery_app.conf.broker_url = os.getenv('CELERY_BROKER_URL', 'redis://localhost:6379/2')
celery_app.conf.result_backend = os.getenv('CELERY_RESULT_BACKEND', 'redis://localhost:6379/3')


@dataclass
class DeepSeekConfig:
    """DeepSeek API 配置"""
    api_key: str
    base_url: str = "https://api.deepseek.com"
    model: str = "deepseek-chat"
    max_tokens: int = 2000
    temperature: float = 0.1
    timeout: int = 30


class DeepSeekClient:
    """DeepSeek API 客户端"""
    
    def __init__(self, config: DeepSeekConfig):
        self.config = config
        self.session = requests.Session()
        self.session.headers.update({
            'Authorization': f'Bearer {config.api_key}',
            'Content-Type': 'application/json'
        })
    
    def chat_completion(self, messages: List[Dict[str, str]]) -> Optional[str]:
        """调用聊天完成 API"""
        try:
            payload = {
                'model': self.config.model,
                'messages': messages,
                'max_tokens': self.config.max_tokens,
                'temperature': self.config.temperature,
                'stream': False
            }
            
            response = self.session.post(
                f"{self.config.base_url}/v1/chat/completions",
                json=payload,
                timeout=self.config.timeout
            )
            
            if response.status_code != 200:
                logger.error(f"API error: {response.status_code}, {response.text}")
                return None
            
            data = response.json()
            
            if 'choices' in data and len(data['choices']) > 0:
                return data['choices'][0]['message']['content'].strip()
            
            return None
            
        except requests.exceptions.RequestException as e:
            logger.error(f"Request error: {e}")
            return None
        except json.JSONDecodeError as e:
            logger.error(f"JSON decode error: {e}")
            return None
        except Exception as e:
            logger.error(f"Unexpected error: {e}")
            return None


class FishingPostAnalyzer:
    """钓鱼帖子分析器"""
    
    def __init__(self, deepseek_client: DeepSeekClient):
        self.client = deepseek_client
    
    def extract_fishing_info(self, title: str, content: str) -> Dict[str, Any]:
        """提取钓鱼相关信息"""
        
        prompt = f"""
请分析以下钓鱼帖子，提取结构化信息，以JSON格式返回：

标题：{title}
内容：{content[:2000]}  # 限制内容长度

请提取以下信息（如果文中没有提到，则返回null）：
1. 钓点位置（location_info）：
   - location_name: 钓点名称
   - address: 详细地址
   - city: 城市
   - coordinates: 坐标信息（如果有）

2. 鱼类信息（fish_info）：
   - species: 鱼种列表
   - catch_count: 钓获数量
   - catch_weight: 总重量（公斤）
   - biggest_fish: 最大鱼重量

3. 钓具装备（equipment）：
   - rod_length: 钓竿长度
   - main_line: 主线号数
   - sub_line: 子线号数
   - hook_spec: 鱼钩规格
   - float_type: 浮漂类型

4. 饵料信息（bait_info）：
   - main_bait: 主要饵料
   - secondary_bait: 辅助饵料
   - nest_material: 窝料

5. 天气环境（weather_env）：
   - weather: 天气状况
   - temperature: 温度
   - wind: 风力风向
   - water_clarity: 水质情况

6. 钓鱼技巧（techniques）：
   - fishing_method: 钓法
   - position_choice: 钓位选择
   - time_period: 最佳时段
   - tips: 技巧要点列表

7. 其他信息（misc）：
   - fishing_date: 钓鱼日期
   - duration: 作钓时长
   - cost: 费用
   - rating: 钓点评分（1-5）

请确保返回的是有效的JSON格式，字段值如果没有信息就设为null。
"""

        messages = [
            {"role": "system", "content": "你是一个专业的钓鱼数据分析师，擅长从钓鱼文章中提取结构化信息。"},
            {"role": "user", "content": prompt}
        ]
        
        response = self.client.chat_completion(messages)
        
        if response:
            try:
                # 尝试解析JSON
                json_match = re.search(r'\{.*\}', response, re.DOTALL)
                if json_match:
                    return json.loads(json_match.group())
                else:
                    logger.warning("No JSON found in AI response")
                    return {}
            except json.JSONDecodeError as e:
                logger.error(f"Failed to parse AI response as JSON: {e}")
                logger.error(f"Response: {response}")
                return {}
        
        return {}
    
    def generate_spot_guide(self, spot_name: str, fishing_posts: List[Dict]) -> Dict[str, Any]:
        """基于多个钓鱼帖子生成钓点攻略"""
        
        # 整理帖子信息
        posts_summary = []
        for post in fishing_posts[:10]:  # 最多取10个帖子
            summary = {
                'title': post.get('title', ''),
                'fish_species': post.get('fish_species', []),
                'equipment': post.get('equipment', {}),
                'bait_info': post.get('bait_info', {}),
                'techniques': post.get('techniques', {})
            }
            posts_summary.append(summary)
        
        prompt = f"""
基于以下多个钓友在"{spot_name}"的垂钓经验，生成一份综合的钓点攻略：

{json.dumps(posts_summary, ensure_ascii=False, indent=2)}

请生成包含以下内容的钓点攻略（JSON格式）：

1. 推荐装备（equipment_guide）：
   - rod_length: 推荐钓竿长度
   - main_line: 推荐主线
   - sub_line: 推荐子线
   - float_type: 推荐浮漂
   - hook_spec: 推荐鱼钩

2. 饵料配方（bait_recipes）：
   - 主饵配方和用法
   - 窝料制作方法
   - 添加剂推荐

3. 钓位建议（position_advice）：
   - 最佳钓位描述
   - 不同季节的钓位选择
   - 注意事项

4. 时间建议（timing_advice）：
   - 最佳作钓时间
   - 季节性规律
   - 天气影响

5. 必备清单（checklist）：
   - 必带装备列表
   - 可选装备
   - 注意事项

6. 目标鱼种（target_fish）：
   - 主要鱼种及其习性
   - 钓法推荐
   - 预期收获

请确保攻略实用性强，适合不同水平的钓友参考。
"""

        messages = [
            {"role": "system", "content": "你是一个资深钓鱼教练，擅长总结钓点攻略和指导钓友。"},
            {"role": "user", "content": prompt}
        ]
        
        response = self.client.chat_completion(messages)
        
        if response:
            try:
                json_match = re.search(r'\{.*\}', response, re.DOTALL)
                if json_match:
                    return json.loads(json_match.group())
            except json.JSONDecodeError as e:
                logger.error(f"Failed to parse guide response: {e}")
        
        return {}


class DatabaseManager:
    """数据库管理器"""
    
    def __init__(self, database_url: str):
        self.database_url = database_url
        self.connection = None
    
    def connect(self):
        """连接数据库"""
        try:
            self.connection = psycopg2.connect(self.database_url)
            return True
        except Exception as e:
            logger.error(f"Failed to connect to database: {e}")
            return False
    
    def disconnect(self):
        """断开数据库连接"""
        if self.connection:
            self.connection.close()
    
    def get_pending_posts(self, limit: int = 10) -> List[Dict]:
        """获取待处理的帖子"""
        if not self.connection:
            return []
        
        try:
            with self.connection.cursor(cursor_factory=RealDictCursor) as cursor:
                cursor.execute("""
                    SELECT id, title, content, raw_data 
                    FROM crawled_data 
                    WHERE data_type = 'FISHING_POST' 
                    AND process_status = 'PENDING'
                    ORDER BY crawl_time DESC
                    LIMIT %s
                """, (limit,))
                
                return [dict(row) for row in cursor.fetchall()]
        except Exception as e:
            logger.error(f"Failed to get pending posts: {e}")
            return []
    
    def update_processed_post(self, post_id: int, ai_result: Dict):
        """更新处理结果"""
        if not self.connection:
            return False
        
        try:
            with self.connection.cursor() as cursor:
                cursor.execute("""
                    UPDATE crawled_data 
                    SET process_status = 'PROCESSED',
                        ai_result = %s,
                        processed_at = %s
                    WHERE id = %s
                """, (
                    json.dumps(ai_result, ensure_ascii=False),
                    datetime.now(),
                    post_id
                ))
                
                self.connection.commit()
                return True
        except Exception as e:
            logger.error(f"Failed to update processed post: {e}")
            self.connection.rollback()
            return False


# Celery 任务
@celery_app.task(name='ai_pipeline.process_fishing_post')
def process_fishing_post(post_data: Dict) -> bool:
    """处理钓鱼帖子的 Celery 任务"""
    try:
        # 初始化 AI 客户端
        config = DeepSeekConfig(
            api_key=os.getenv('DEEPSEEK_API_KEY', ''),
            base_url=os.getenv('DEEPSEEK_BASE_URL', 'https://api.deepseek.com')
        )
        
        if not config.api_key:
            logger.error("DeepSeek API key not configured")
            return False
        
        client = DeepSeekClient(config)
        analyzer = FishingPostAnalyzer(client)
        
        # 提取信息
        title = post_data.get('title', '')
        content = post_data.get('content', '')
        
        ai_result = analyzer.extract_fishing_info(title, content)
        
        if ai_result:
            # 更新数据库
            db_manager = DatabaseManager(os.getenv('DATABASE_URL'))
            if db_manager.connect():
                post_id = post_data.get('id')
                if post_id:
                    success = db_manager.update_processed_post(post_id, ai_result)
                    db_manager.disconnect()
                    return success
        
        return False
        
    except Exception as e:
        logger.error(f"Error processing fishing post: {e}")
        return False


@celery_app.task(name='ai_pipeline.generate_spot_guides')
def generate_spot_guides():
    """生成钓点攻略的批处理任务"""
    try:
        config = DeepSeekConfig(
            api_key=os.getenv('DEEPSEEK_API_KEY', ''),
            base_url=os.getenv('DEEPSEEK_BASE_URL', 'https://api.deepseek.com')
        )
        
        if not config.api_key:
            logger.error("DeepSeek API key not configured")
            return False
        
        client = DeepSeekClient(config)
        analyzer = FishingPostAnalyzer(client)
        db_manager = DatabaseManager(os.getenv('DATABASE_URL'))
        
        if not db_manager.connect():
            return False
        
        # TODO: 实现钓点攻略生成逻辑
        # 1. 获取热门钓点
        # 2. 收集相关帖子
        # 3. 生成攻略
        # 4. 保存到数据库
        
        logger.info("Spot guide generation completed")
        db_manager.disconnect()
        return True
        
    except Exception as e:
        logger.error(f"Error generating spot guides: {e}")
        return False


def main():
    """主函数，用于测试"""
    # 配置测试
    config = DeepSeekConfig(
        api_key=os.getenv('DEEPSEEK_API_KEY', 'your-api-key'),
        base_url=os.getenv('DEEPSEEK_BASE_URL', 'https://api.deepseek.com')
    )
    
    if not config.api_key or config.api_key == 'your-api-key':
        print("请配置 DEEPSEEK_API_KEY 环境变量")
        return
    
    # 测试 API 连接
    client = DeepSeekClient(config)
    analyzer = FishingPostAnalyzer(client)
    
    # 测试数据
    test_title = "东湖钓鲫鱼，收获满满"
    test_content = """
    今天早上6点到东湖钓鱼，选择了磨山附近的一个安静钓位。
    用3.6米台钓竿，1.5号主线，0.8号子线，4号袖钩。
    饵料用的蚯蚓，窝料是酒米。
    天气晴朗，微风，水质清澈。
    从早上6点钓到11点，一共钓了12条鲫鱼，最大的有半斤重。
    """
    
    print("正在分析测试数据...")
    result = analyzer.extract_fishing_info(test_title, test_content)
    
    if result:
        print("分析结果：")
        print(json.dumps(result, ensure_ascii=False, indent=2))
    else:
        print("分析失败")


if __name__ == "__main__":
    main()