-- 创建 PostGIS 扩展
CREATE EXTENSION IF NOT EXISTS postgis;

-- 创建用户表
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    openid VARCHAR(100) UNIQUE NOT NULL,
    nickname VARCHAR(100),
    avatar_url VARCHAR(500),
    city VARCHAR(50),
    fishing_level VARCHAR(20) DEFAULT '新手',
    total_catches INTEGER DEFAULT 0,
    total_trips INTEGER DEFAULT 0,
    is_active BOOLEAN DEFAULT TRUE,
    last_login_at BIGINT
);

-- 创建钓点表
CREATE TABLE spots (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    name VARCHAR(100) NOT NULL,
    location GEOMETRY(POINT, 4326) NOT NULL,
    city_code VARCHAR(10),
    spot_type VARCHAR(20) NOT NULL,
    address VARCHAR(200),
    parking_info TEXT,
    fee_info TEXT,
    cover_images JSONB DEFAULT '[]',
    fish_species JSONB DEFAULT '[]',
    ai_summary TEXT,
    status VARCHAR(20) DEFAULT 'active',
    view_count INTEGER DEFAULT 0,
    rating DECIMAL(3,2) DEFAULT 0,
    review_count INTEGER DEFAULT 0
);

-- 创建钓点攻略表
CREATE TABLE spot_guides (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    spot_id INTEGER NOT NULL REFERENCES spots(id) ON DELETE CASCADE,
    rod_length VARCHAR(50),
    main_line VARCHAR(50),
    sub_line VARCHAR(50),
    float_type VARCHAR(50),
    hook_spec VARCHAR(50),
    bait_recipes JSONB DEFAULT '{}',
    position_advice TEXT,
    checklist JSONB DEFAULT '[]',
    generation_source VARCHAR(20) DEFAULT 'MANUAL',
    reviewed BOOLEAN DEFAULT FALSE,
    reviewed_by INTEGER,
    reviewed_at BIGINT
);

-- 创建用户收藏表
CREATE TABLE user_favorites (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    spot_id INTEGER NOT NULL REFERENCES spots(id) ON DELETE CASCADE,
    UNIQUE(user_id, spot_id)
);

-- 创建渔获打卡表
CREATE TABLE catch_logs (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    spot_id INTEGER NOT NULL REFERENCES spots(id) ON DELETE CASCADE,
    photo_urls JSONB DEFAULT '[]',
    fish_species VARCHAR(100),
    fish_count INTEGER DEFAULT 0,
    fish_weight DECIMAL(10,2) DEFAULT 0,
    note TEXT,
    latitude DECIMAL(10,8),
    longitude DECIMAL(11,8),
    temperature DECIMAL(5,2),
    pressure DECIMAL(7,2),
    wind_direction VARCHAR(20),
    wind_speed DECIMAL(5,2),
    weather VARCHAR(50),
    moon_phase VARCHAR(20),
    is_public BOOLEAN DEFAULT TRUE,
    like_count INTEGER DEFAULT 0,
    comment_count INTEGER DEFAULT 0
);

-- 创建打卡评论表
CREATE TABLE catch_comments (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    catch_log_id INTEGER NOT NULL REFERENCES catch_logs(id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    content TEXT NOT NULL,
    reply_to_id INTEGER REFERENCES catch_comments(id) ON DELETE CASCADE
);

-- 创建打卡点赞表
CREATE TABLE catch_likes (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    catch_log_id INTEGER NOT NULL REFERENCES catch_logs(id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    UNIQUE(catch_log_id, user_id)
);

-- 创建钓点评价表
CREATE TABLE spot_reviews (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    spot_id INTEGER NOT NULL REFERENCES spots(id) ON DELETE CASCADE,
    content TEXT,
    rating INTEGER CHECK (rating >= 1 AND rating <= 5),
    UNIQUE(user_id, spot_id)
);

-- 创建爬虫数据表
CREATE TABLE crawled_data (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    source_url VARCHAR(500) NOT NULL,
    source_type VARCHAR(50),
    title VARCHAR(200),
    raw_content TEXT,
    parsed_json JSONB DEFAULT '{}',
    spot_id INTEGER REFERENCES spots(id) ON DELETE SET NULL,
    status VARCHAR(20) DEFAULT 'PENDING',
    error_message TEXT,
    processed_at BIGINT,
    retry_count INTEGER DEFAULT 0,
    ai_processed BOOLEAN DEFAULT FALSE,
    ai_extracted_data JSONB DEFAULT '{}',
    ai_confidence DECIMAL(5,4) DEFAULT 0,
    content_type VARCHAR(50),
    keywords JSONB DEFAULT '[]'
);

-- 创建爬虫任务表
CREATE TABLE crawl_tasks (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    task_type VARCHAR(50) NOT NULL,
    target_url VARCHAR(500) NOT NULL,
    parameters JSONB DEFAULT '{}',
    priority INTEGER DEFAULT 1,
    status VARCHAR(20) DEFAULT 'PENDING',
    scheduled_at BIGINT,
    started_at BIGINT,
    completed_at BIGINT,
    error_message TEXT,
    retry_count INTEGER DEFAULT 0,
    max_retries INTEGER DEFAULT 3,
    result_count INTEGER DEFAULT 0,
    result_summary JSONB DEFAULT '{}'
);

-- 创建AI处理日志表
CREATE TABLE ai_processing_logs (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    crawled_data_id INTEGER NOT NULL REFERENCES crawled_data(id) ON DELETE CASCADE,
    task_type VARCHAR(50) NOT NULL,
    input_data JSONB DEFAULT '{}',
    output_data JSONB DEFAULT '{}',
    model_name VARCHAR(100),
    confidence DECIMAL(5,4) DEFAULT 0,
    processing_time BIGINT,
    tokens_used INTEGER DEFAULT 0,
    success BOOLEAN DEFAULT FALSE,
    error_message TEXT
);

-- 创建索引
CREATE INDEX idx_users_openid ON users(openid);
CREATE INDEX idx_users_city ON users(city);
CREATE INDEX idx_users_fishing_level ON users(fishing_level);
CREATE INDEX idx_users_deleted_at ON users(deleted_at);

CREATE INDEX idx_spots_location ON spots USING GIST(location);
CREATE INDEX idx_spots_city_code ON spots(city_code);
CREATE INDEX idx_spots_spot_type ON spots(spot_type);
CREATE INDEX idx_spots_status ON spots(status);
CREATE INDEX idx_spots_name ON spots(name);
CREATE INDEX idx_spots_deleted_at ON spots(deleted_at);

CREATE INDEX idx_spot_guides_spot_id ON spot_guides(spot_id);
CREATE INDEX idx_spot_guides_generation_source ON spot_guides(generation_source);
CREATE INDEX idx_spot_guides_reviewed ON spot_guides(reviewed);
CREATE INDEX idx_spot_guides_deleted_at ON spot_guides(deleted_at);

CREATE INDEX idx_user_favorites_user_id ON user_favorites(user_id);
CREATE INDEX idx_user_favorites_spot_id ON user_favorites(spot_id);
CREATE INDEX idx_user_favorites_deleted_at ON user_favorites(deleted_at);

CREATE INDEX idx_catch_logs_user_id ON catch_logs(user_id);
CREATE INDEX idx_catch_logs_spot_id ON catch_logs(spot_id);
CREATE INDEX idx_catch_logs_created_at ON catch_logs(created_at);
CREATE INDEX idx_catch_logs_is_public ON catch_logs(is_public);
CREATE INDEX idx_catch_logs_deleted_at ON catch_logs(deleted_at);

CREATE INDEX idx_catch_comments_catch_log_id ON catch_comments(catch_log_id);
CREATE INDEX idx_catch_comments_user_id ON catch_comments(user_id);
CREATE INDEX idx_catch_comments_reply_to_id ON catch_comments(reply_to_id);
CREATE INDEX idx_catch_comments_deleted_at ON catch_comments(deleted_at);

CREATE INDEX idx_catch_likes_catch_log_id ON catch_likes(catch_log_id);
CREATE INDEX idx_catch_likes_user_id ON catch_likes(user_id);
CREATE INDEX idx_catch_likes_deleted_at ON catch_likes(deleted_at);

CREATE INDEX idx_spot_reviews_user_id ON spot_reviews(user_id);
CREATE INDEX idx_spot_reviews_spot_id ON spot_reviews(spot_id);
CREATE INDEX idx_spot_reviews_rating ON spot_reviews(rating);
CREATE INDEX idx_spot_reviews_deleted_at ON spot_reviews(deleted_at);

CREATE INDEX idx_crawled_data_source_url ON crawled_data(source_url);
CREATE INDEX idx_crawled_data_source_type ON crawled_data(source_type);
CREATE INDEX idx_crawled_data_spot_id ON crawled_data(spot_id);
CREATE INDEX idx_crawled_data_status ON crawled_data(status);
CREATE INDEX idx_crawled_data_ai_processed ON crawled_data(ai_processed);
CREATE INDEX idx_crawled_data_content_type ON crawled_data(content_type);
CREATE INDEX idx_crawled_data_deleted_at ON crawled_data(deleted_at);

CREATE INDEX idx_crawl_tasks_task_type ON crawl_tasks(task_type);
CREATE INDEX idx_crawl_tasks_priority ON crawl_tasks(priority);
CREATE INDEX idx_crawl_tasks_status ON crawl_tasks(status);
CREATE INDEX idx_crawl_tasks_scheduled_at ON crawl_tasks(scheduled_at);
CREATE INDEX idx_crawl_tasks_deleted_at ON crawl_tasks(deleted_at);

CREATE INDEX idx_ai_processing_logs_crawled_data_id ON ai_processing_logs(crawled_data_id);
CREATE INDEX idx_ai_processing_logs_task_type ON ai_processing_logs(task_type);
CREATE INDEX idx_ai_processing_logs_success ON ai_processing_logs(success);
CREATE INDEX idx_ai_processing_logs_deleted_at ON ai_processing_logs(deleted_at);

-- 创建全文搜索索引
CREATE INDEX idx_spots_name_gin ON spots USING GIN(to_tsvector('chinese', name));
CREATE INDEX idx_spots_address_gin ON spots USING GIN(to_tsvector('chinese', address));
CREATE INDEX idx_crawled_data_title_gin ON crawled_data USING GIN(to_tsvector('chinese', title));

-- 添加触发器更新 updated_at 字段
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_spots_updated_at BEFORE UPDATE ON spots
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_spot_guides_updated_at BEFORE UPDATE ON spot_guides
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_user_favorites_updated_at BEFORE UPDATE ON user_favorites
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_catch_logs_updated_at BEFORE UPDATE ON catch_logs
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_catch_comments_updated_at BEFORE UPDATE ON catch_comments
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_catch_likes_updated_at BEFORE UPDATE ON catch_likes
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_spot_reviews_updated_at BEFORE UPDATE ON spot_reviews
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_crawled_data_updated_at BEFORE UPDATE ON crawled_data
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_crawl_tasks_updated_at BEFORE UPDATE ON crawl_tasks
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_ai_processing_logs_updated_at BEFORE UPDATE ON ai_processing_logs
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();