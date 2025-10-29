create table ob_activity_sepolia
(
    id                 bigint auto_increment comment '主键'
        primary key,
    activity_type      tinyint                 not null comment '(1:Buy,2:Mint,3:List,4:Cancel Listing,5:Cancel Offer,6.Make Offer,7.Sell,8.Transfer,9.collection-bid,10.item-bid)',
    maker              varchar(42)             null comment '对于buy,sell,listing,transfer类型指的是nft流转的起始方, 即卖方address。对于其他类型可以理解为发起方，如make offer谁发起的from就是谁的地址',
    taker              varchar(42)             null comment '目标方,和maker相对',
    marketplace_id     tinyint     default 0   not null,
    collection_address varchar(42)             null,
    token_id           varchar(128)            null,
    currency_address   varchar(42) default '1' not null comment '货币类型(1表示eth)',
    price              decimal(30) default 0   not null comment 'nft 价格',
    sell_price         decimal(30) default 0   not null comment '池子相关数据,出售价格',
    buy_price          decimal(30) default 0   not null comment '池子相关数据,购买价格',
    block_number       bigint      default 0   not null comment '区块号',
    tx_hash            varchar(66)             null comment '交易事务hash',
    event_time         bigint                  null comment '链上事件发生的时间',
    create_time        bigint                  null comment '创建时间',
    update_time        bigint                  null comment '更新时间',
    constraint index_tx_collection_token_type
        unique (tx_hash, collection_address, token_id, activity_type)
)
    collate = utf8mb4_general_ci;

create table ob_collection_sepolia
(
    id                 bigint auto_increment comment '主键'
        primary key,
    symbol             varchar(128)         not null comment '项目标识',
    chain_id           bigint    default 1  not null comment '链类型(1:以太坊)',
    auth               tinyint    default 0 not null comment '认证(0:默认未认证1:认证通过2:认证不通过)',
    token_standard     bigint               not null comment '合约实现标准',
    name               varchar(128)         not null comment '项目名称',
    creator            varchar(42)          not null comment '创建者',
    address            varchar(42)          not null comment '链上合约地址',
    owner_amount       bigint     default 0 not null comment '拥有item人数',
    item_amount        bigint     default 0 not null comment '该项目NFT的发行总量',
    description        varchar(2048)        null comment '项目描述',
    website            varchar(512)         null comment '项目官网地址',
    twitter            varchar(512)         null comment '项目twitter地址',
    discord            varchar(512)         null comment '项目 discord 地址',
    instagram          varchar(512)         null comment '项目 instagram 地址',
    floor_price        decimal(30)          null comment '整个collection中item的最低的listing价格',
    sale_price         decimal(30)          null comment '整个collection中bid的最高的价格',
    volume_total       decimal(30)          null comment '总交易量',
    image_uri          varchar(512)         null comment '项目封面图的链接',
    banner_uri         varchar(512)         null comment 'banner image uri',
    opensea_ban_scan   tinyint    default 0 null comment '（0.未扫描 1扫描过）',
    is_syncing         tinyint(1) default 0 not null,
    history_sale_sync  tinyint    default 0 not null,
    history_overview   int        default 0 not null comment '是否生成历史overview 0:已经生成 1:等待生成 2:生成错误',
    floor_price_status int        default 0 not null,
    create_time        bigint               null comment '创建时间',
    update_time        bigint               null comment '更新时间',
    constraint index_unique_address
        unique (address)
)
    collate = utf8mb4_general_ci;

create index index_collection_token_type
    on ob_activity_sepolia (collection_address, token_id, activity_type);

create index index_hash_collection_token_type
    on ob_activity_sepolia (tx_hash, collection_address, token_id, activity_type);

create index index_tx_collection_token_type_time
    on ob_activity_sepolia (tx_hash, collection_address, token_id, activity_type, event_time);

create table ob_collection_floor_price_sepolia
(
    id                 bigint auto_increment comment '主键'
        primary key,
    collection_address varchar(42) not null comment '链上合约地址',
    price              decimal(30) null comment 'token 价格',
    event_time         bigint      null comment '事件时间',
    create_time        bigint      null comment '创建时间',
    update_time        bigint      null comment '更新时间',
    constraint index_price
        unique (collection_address, price, event_time)
)
    collate = utf8mb4_general_ci;

create index index_collection_address
    on ob_collection_floor_price_sepolia (collection_address);

create index index_event_time
    on ob_collection_floor_price_sepolia (event_time);

create table ob_collection_import_record_sepolia
(
    id                 bigint auto_increment comment '主键'
        primary key,
    collection_address varchar(42)              not null,
    msg                varchar(1600) default '' not null,
    finished_stage     tinyint(1)    default 0  not null comment '已完成的阶段。0表示加入任务，1表示导入collection完成，2全部完成(指item导入完成，photo不好记录不影响此处的阶段)',
    create_time        bigint                   not null,
    update_time        bigint                   not null
)
    collate = utf8mb4_general_ci;

create table ob_global_collection_sepolia
(
    id                 bigint auto_increment comment '主键'
        primary key,
    collection_address varchar(42)       not null,
    token_standard     tinyint default 0 not null,
    import_status      tinyint default 0 not null,
    create_time        bigint            not null,
    update_time        bigint            not null
)
    collate = utf8mb4_general_ci;

-- create table ob_item_sepolia
-- (
--     id                 bigint auto_increment comment '主键'
--         primary key,
--     chain_id           bigint      default 1                     not null comment '链类型',
--     token_id           varchar(128)                               not null comment 'token_id',
--     name               varchar(128)                               not null comment 'nft名称',
--     owner              varchar(42)                                null comment '拥有者',
--     collection_address varchar(42)                                null comment '合约地址',
--     creator            varchar(42)                                not null comment '创建者',
--     supply             bigint                                     not null comment 'item最多可以有多少份',
--     list_price         decimal(30)                                null comment '上架价格',
--     list_time          bigint                                     null comment '上架时间',
--     sale_price         decimal(30)                                null comment '销售价格',
--     views              bigint                                     null comment '浏览量',
--     is_opensea_banned  tinyint(1)   default 0                     null comment '是否被opensea标记禁止交易',
--     create_time        bigint                                     null comment '创建时间',
--     update_time        bigint                                     null comment '更新时间',
--     constraint index_collection_token
--         unique (collection_address, token_id)
-- )
--     collate = utf8mb4_general_ci;

-- create index index_collection_item_name
--     on ob_item_sepolia (collection_address, token_id, name);

-- create index index_collection_owner
--     on ob_item_sepolia (collection_address, owner);

-- create index index_collection_token_owner
--     on ob_item_sepolia (collection_address, token_id, owner);

-- create index index_owner
--     on ob_item_sepolia (owner);

CREATE TABLE ob_item_sepolia (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY COMMENT '主键',

    -- ===== 基础字段 =====
    chain_id BIGINT DEFAULT 1 NOT NULL COMMENT '链类型',
    collection_address VARCHAR(42) NOT NULL COMMENT '合约地址',
    token_id VARCHAR(128) NOT NULL COMMENT 'NFT tokenId',
    name VARCHAR(255) NOT NULL COMMENT 'NFT 名称',
    description TEXT COMMENT 'NFT 描述',
    image_url TEXT COMMENT 'NFT 图像 URL',
    owner VARCHAR(42) COMMENT '当前持有人',
    creator VARCHAR(42) NOT NULL COMMENT '创建者',
    supply BIGINT DEFAULT 1 NOT NULL COMMENT '可存在的最大份数',

    -- ===== 上架/交易信息 =====
    list_price DECIMAL(30, 10) COMMENT '上架价格',
    list_time BIGINT COMMENT '上架时间（时间戳）',
    sale_price DECIMAL(30, 10) COMMENT '销售价格',
    views BIGINT DEFAULT 0 COMMENT '浏览量',
    is_opensea_banned BOOLEAN DEFAULT FALSE COMMENT '是否被 opensea 禁止交易',

    -- ===== 可编程 NFT 扩展字段 =====
    is_master BOOLEAN DEFAULT FALSE COMMENT '是否 Master NFT',
    print_number INT DEFAULT 0 COMMENT 'Print Edition 编号',
    from_master BIGINT COMMENT '来源 Master ID',
    usage_limit INT DEFAULT 0 COMMENT '初始可用次数',
    remaining_uses INT DEFAULT 0 COMMENT '剩余可用次数',
    transfer_locked BOOLEAN DEFAULT FALSE COMMENT '是否锁定转移',
    royalty_receiver VARCHAR(42) COMMENT '版税收款人',
    royalty_bps INT DEFAULT 0 COMMENT '版税比例 (bps)',
    tx_hash VARCHAR(66) COMMENT '铸造交易哈希',
    block_number BIGINT COMMENT '区块高度',

    -- ===== 时间字段 =====
    create_time TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    update_time TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP COMMENT '更新时间',

    -- ===== 约束与索引 =====
    CONSTRAINT uniq_collection_token UNIQUE (collection_address, token_id)
);

-- === 索引建议 ===
CREATE INDEX idx_owner ON ob_item_sepolia (owner);
CREATE INDEX idx_creator ON ob_item_sepolia (creator);
CREATE INDEX idx_txhash ON ob_item_sepolia (tx_hash);
CREATE INDEX idx_block ON ob_item_sepolia (block_number);

    collate = utf8mb4_general_ci;

create table ob_item_trait_sepolia
(
    id                 bigint auto_increment comment '主键'
        primary key,
    collection_address varchar(42)  not null comment 'collection主键',
    token_id           varchar(128) not null comment 'item主键',
    trait              varchar(128) not null comment '属性名称',
    trait_value        varchar(512) not null comment '属性值',
    create_time        bigint       null comment '创建时间',
    update_time        bigint       null comment '更新时间'
)
    collate = utf8mb4_general_ci;

create index index_collection_token
    on ob_item_trait_sepolia (collection_address, token_id);

create index index_collection_trait_value
    on ob_item_trait_sepolia (collection_address, trait, trait_value);

create index index_trait_value
    on ob_item_trait_sepolia (trait, trait_value);

create table ob_order_sepolia
(
    id                 bigint auto_increment comment '主键'
        primary key,
    marketplace_id     tinyint     default 0   not null comment '0.locol 1.opensea 2.looks 3.x2y2',
    collection_address varchar(42)             null,
    token_id           varchar(128)            null,
    order_id           varchar(66)             not null comment '订单hash',
    order_status       tinyint     default 0   not null comment '标记订单状态',
    event_time         bigint                  null comment '订单时间',
    expire_time        bigint                  null,
    price              decimal(30) default 0   not null,
    maker              varchar(42)             null,
    taker              varchar(42)             null,
    quantity_remaining bigint      default 0   not null,
    size               bigint      default 1   not null,
    currency_address   varchar(42) default '1' not null,
    order_type         tinyint                 not null,
    salt               bigint      default 0   null,
    create_time        bigint                  null comment '创建时间',
    update_time        bigint                  null comment '更新时间',
    constraint index_hash
        unique (order_id)
)
    collate = utf8mb4_general_ci;

create index index_collection_maker_status_type_market_token_id
    on ob_order_sepolia (collection_address, maker, order_status, order_type, marketplace_id, token_id);

create index index_collection_token
    on ob_order_sepolia (collection_address, token_id);

create table ob_user
(
    id          bigint auto_increment comment '主键'
        primary key,
    address     varchar(66)          not null comment '用户地址',
    is_allowed  tinyint(1) default 0 not null comment '是否允许用户访问',
    is_signed   tinyint(1) default 0 null,
    create_time bigint               null comment '创建时间',
    update_time bigint               null comment '更新时间',
    constraint index_address
        unique (address)
)
    collate = utf8mb4_general_ci;

create table ob_indexed_status
(
    id                 bigint auto_increment comment '主键'
        primary key,
    chain_id           bigint  default 1 not null comment '链id (1:以太坊, 56: BSC)',
    last_indexed_block bigint  default 0 null comment '区块号',
    last_indexed_time  bigint            null comment '最后同步时间戳',
    index_type         tinyint default 0 not null comment '0:activity, 1:trade info, 2:listing,3:sale,4:exchange,5:floor price',
    create_time        bigint            null,
    update_time        bigint            null
)
    collate = utf8mb4_general_ci;


CREATE TABLE ob_auction_sepolia (
    id                 BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT '主键ID，本地自增',
    chain_id           BIGINT           NOT NULL DEFAULT 1 COMMENT '链ID，例如1=ETH主网',
    auction_id         BIGINT           NOT NULL COMMENT '链上拍卖编号',
    seller             VARCHAR(42)      NOT NULL COMMENT '卖家地址',
    nft_collection     VARCHAR(42)      NOT NULL COMMENT 'NFT合约地址',
    token_id           VARCHAR(128)     NOT NULL COMMENT 'NFT TokenID',
    currency           VARCHAR(42)      NOT NULL COMMENT '竞价货币地址，address(0)代表ETH',
    min_bid            DECIMAL(40, 0)   NOT NULL COMMENT '起拍价',
    highest_bid        DECIMAL(40, 0)   DEFAULT 0 COMMENT '当前最高出价',
    highest_bidder     VARCHAR(42)      DEFAULT NULL COMMENT '最高出价者地址',
    end_time           BIGINT           NOT NULL COMMENT '拍卖结束时间戳（秒）',
    settled            TINYINT(1)       NOT NULL DEFAULT 0 COMMENT '是否已结算：0=未结算,1=已结算',
    block_number       BIGINT           DEFAULT NULL COMMENT '事件所在区块号',
    create_time        BIGINT           NOT NULL COMMENT '事件创建时间戳（链上或本地）',
    update_time        BIGINT           DEFAULT NULL COMMENT '更新时间戳',
    INDEX idx_seller (seller),
    INDEX idx_collection (nft_collection),
    INDEX idx_token (token_id),
    INDEX idx_endtime (end_time),
    UNIQUE KEY uk_chain_auction (chain_id, auction_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='NFT拍卖表';


CREATE TABLE ob_nft_usage_record_sepolia (
    id                  BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT '主键ID',
    chain_id            BIGINT          NOT NULL DEFAULT 1 COMMENT '链ID，例如1=ETH主网',
    collection_address  VARCHAR(42)     NOT NULL COMMENT 'NFT合约地址',
    token_id            VARCHAR(128)    NOT NULL COMMENT 'NFT的tokenId',
    usage_limit         BIGINT          DEFAULT NULL COMMENT 'NFT使用总次数上限',
    remaining_uses      BIGINT          DEFAULT NULL COMMENT '核销后的剩余可用次数',
    event_time          BIGINT          NOT NULL COMMENT '事件发生时间(链上block.timestamp)',
    block_number        BIGINT          DEFAULT NULL COMMENT '事件所在区块号',
    create_time         BIGINT          DEFAULT NULL COMMENT '落库时间戳（本地）',
    INDEX idx_collection (collection_address),
    INDEX idx_token (token_id),
    INDEX idx_eventtime (event_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='NFT核销记录表';

