package multi

import (
	"fmt"
)

const (
	UnSettled = 0
	Settled   = 1
)

type Auction struct {
	ID            int64  `gorm:"primaryKey;autoIncrement;column:id" json:"id"`                          // 主键ID
	ChainID       int64  `gorm:"column:chain_id;not null;default:1" json:"chain_id"`                    // 链ID
	AuctionID     int64  `gorm:"column:auction_id;not null" json:"auction_id"`                          // 链上拍卖编号
	Seller        string `gorm:"column:seller;type:varchar(42);not null" json:"seller"`                 // 卖家地址
	NftCollection string `gorm:"column:nft_collection;type:varchar(42);not null" json:"nft_collection"` // NFT合约地址
	TokenID       string `gorm:"column:token_id;type:varchar(128);not null" json:"token_id"`            // Token ID（字符串存储防溢出）
	Currency      string `gorm:"column:currency;type:varchar(42);not null" json:"currency"`             // 竞价货币地址
	MinBid        string `gorm:"column:min_bid;type:decimal(40,0);not null" json:"min_bid"`             // 起拍价
	HighestBid    string `gorm:"column:highest_bid;type:decimal(40,0)" json:"highest_bid"`              // 当前最高出价
	HighestBidder string `gorm:"column:highest_bidder;type:varchar(42)" json:"highest_bidder"`          // 当前最高出价者
	EndTime       int64  `gorm:"column:end_time;not null" json:"end_time"`                              // 拍卖结束时间（秒）
	Settled       bool   `gorm:"column:settled;not null;default:false" json:"settled"`                  // 是否已结算
	BlockNumber   int64  `gorm:"column:block_number" json:"block_number"`                               // 区块号
	CreateTime    int64  `gorm:"column:create_time;not null" json:"create_time"`                        // 创建时间戳（链上或本地）
	UpdateTime    int64  `gorm:"column:update_time" json:"update_time"`                                 // 更新时间戳
}

func AuctionTableName(chainName string) string {
	return fmt.Sprintf("ob_auction_%s", chainName)
}

type NFTUsageRecord struct {
	ID                int64  `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	ChainID           int64  `gorm:"column:chain_id;not null;default:1" json:"chain_id"`
	CollectionAddress string `gorm:"column:collection_address;type:varchar(42);not null" json:"collection_address"`
	TokenID           string `gorm:"column:token_id;type:varchar(128);not null" json:"token_id"`
	UsageLimit        int64  `gorm:"column:usage_limit" json:"usage_limit"`
	RemainingUses     int64  `gorm:"column:remaining_uses" json:"remaining_uses"`
	EventTime         int64  `gorm:"column:event_time;not null" json:"event_time"`
	BlockNumber       int64  `gorm:"column:block_number" json:"block_number"`
	CreateTime        int64  `gorm:"column:create_time" json:"create_time"`
}

func NFTUsageRecordTableName(chainName string) string {
	return fmt.Sprintf("ob_nft_usage_record_%s", chainName)
}
