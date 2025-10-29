package multi

import (
	"fmt"

	"github.com/shopspring/decimal"
)

type Item struct {
	Id                int64  `gorm:"column:id;primaryKey;autoIncrement;comment:主键" json:"id"`                                    // 主键
	ChainId           int64  `gorm:"column:chain_id;default:1;not null;comment:链类型" json:"chain_id"`                             // 链类型
	CollectionAddress string `gorm:"column:collection_address;type:varchar(42);not null;comment:合约地址" json:"collection_address"` // 合约地址
	TokenId           string `gorm:"column:token_id;type:varchar(128);not null;comment:NFT tokenId" json:"token_id"`             // NFT tokenId
	Name              string `gorm:"column:name;type:varchar(255);not null;comment:NFT 名称" json:"name"`                          // NFT 名称
	Description       string `gorm:"column:description;type:text;comment:NFT 描述" json:"description"`                             // NFT 描述
	ImageUrl          string `gorm:"column:image_url;type:text;comment:NFT 图像 URL" json:"image_url"`                             // NFT 图像 URL
	Owner             string `gorm:"column:owner;type:varchar(42);comment:当前持有人" json:"owner"`                                   // 当前持有人
	Creator           string `gorm:"column:creator;type:varchar(42);not null;comment:创建者" json:"creator"`                        // 创建者
	Supply            int64  `gorm:"column:supply;default:1;not null;comment:可存在的最大份数" json:"supply"`                            // 可存在的最大份数

	ListPrice       decimal.Decimal `gorm:"column:list_price;type:decimal(30,10);comment:上架价格" json:"list_price"`                     // 上架价格
	ListTime        int64           `gorm:"column:list_time;type:bigint;comment:上架时间（时间戳）" json:"list_time"`                          // 上架时间
	SalePrice       decimal.Decimal `gorm:"column:sale_price;type:decimal(30,10);comment:销售价格" json:"sale_price"`                     // 销售价格
	Views           int64           `gorm:"column:views;default:0;comment:浏览量" json:"views"`                                          // 浏览量
	IsOpenseaBanned bool            `gorm:"column:is_opensea_banned;default:false;comment:是否被 opensea 禁止交易" json:"is_opensea_banned"` // 是否被 opensea 禁止交易

	IsMaster        bool   `gorm:"column:is_master;default:false;comment:是否 Master NFT" json:"is_master"`          // 是否 Master NFT
	PrintNumber     int    `gorm:"column:print_number;default:0;comment:Print Edition 编号" json:"print_number"`     // Print Edition 编号
	FromMaster      int64  `gorm:"column:from_master;comment:来源 Master ID" json:"from_master"`                     // 来源 Master ID
	UsageLimit      int    `gorm:"column:usage_limit;default:0;comment:初始可用次数" json:"usage_limit"`                 // 初始可用次数
	RemainingUses   int    `gorm:"column:remaining_uses;default:0;comment:剩余可用次数" json:"remaining_uses"`           // 剩余可用次数
	TransferLocked  bool   `gorm:"column:transfer_locked;default:false;comment:是否锁定转移" json:"transfer_locked"`     // 是否锁定转移
	RoyaltyReceiver string `gorm:"column:royalty_receiver;type:varchar(42);comment:版税收款人" json:"royalty_receiver"` // 版税收款人
	RoyaltyBps      int    `gorm:"column:royalty_bps;default:0;comment:版税比例(bps)" json:"royalty_bps"`              // 版税比例 (bps)
	TxHash          string `gorm:"column:tx_hash;type:varchar(66);comment:铸造交易哈希" json:"tx_hash"`                  // 铸造交易哈希
	BlockNumber     int64  `gorm:"column:block_number;comment:区块高度" json:"block_number"`                           // 区块高度

	CreateTime int64 `gorm:"column:create_time;type:bigint;autoCreateTime:milli;comment:创建时间" json:"create_time"` // 创建时间
	UpdateTime int64 `gorm:"column:update_time;type:bigint;autoUpdateTime:milli;comment:更新时间" json:"update_time"` // 更新时间
}

func ItemTableName(chainName string) string {
	return fmt.Sprintf("ob_item_%s", chainName)
}
