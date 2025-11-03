package nftindexer

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ProjectsTask/WhimLandBase/chain/chainclient"
	"github.com/ProjectsTask/WhimLandBase/chain/types"
	"github.com/ProjectsTask/WhimLandBase/logger/xzap"
	"github.com/ProjectsTask/WhimLandBase/ordermanager"
	"github.com/ProjectsTask/WhimLandBase/stores/gdb/orderbookmodel/base"
	"github.com/ProjectsTask/WhimLandBase/stores/gdb/orderbookmodel/multi"
	"github.com/ProjectsTask/WhimLandBase/stores/xkv"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	ethereumTypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/zeromicro/go-zero/core/threading"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/ProjectsTask/WhimLandSync/service/config"
)

const (
	EventIndexType   = 6
	SleepInterval    = 10 // in seconds
	SyncBlockPeriod  = 5
	LogMakeTopic     = "0xfc37f2ff950f95913eb7182357ba3c14df60ef354bc7d6ab1ba2815f249fffe6"
	LogCancelTopic   = "0x0ac8bb53fac566d7afc05d8b4df11d7690a7b27bdc40b54e4060f9b21fb849bd"
	LogMatchTopic    = "0xf629aecab94607bc43ce4aebd564bf6e61c7327226a797b002de724b9944b20e"
	NftManagerAbi    = `[{"type":"constructor","inputs":[],"stateMutability":"nonpayable"},{"type":"receive","stateMutability":"payable"},{"type":"function","name":"TokenTransfer","inputs":[{"name":"from","type":"address","internalType":"address"},{"name":"to","type":"address","internalType":"address"},{"name":"tokenId","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"approve","inputs":[{"name":"to","type":"address","internalType":"address"},{"name":"tokenId","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"balanceOf","inputs":[{"name":"owner","type":"address","internalType":"address"}],"outputs":[{"name":"","type":"uint256","internalType":"uint256"}],"stateMutability":"view"},{"type":"function","name":"baseURI","inputs":[],"outputs":[{"name":"","type":"string","internalType":"string"}],"stateMutability":"view"},{"type":"function","name":"burn","inputs":[{"name":"tokenId","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"editer","inputs":[],"outputs":[{"name":"","type":"address","internalType":"address"}],"stateMutability":"view"},{"type":"function","name":"fromMaster","inputs":[{"name":"","type":"uint256","internalType":"uint256"}],"outputs":[{"name":"","type":"uint256","internalType":"uint256"}],"stateMutability":"view"},{"type":"function","name":"getApproved","inputs":[{"name":"tokenId","type":"uint256","internalType":"uint256"}],"outputs":[{"name":"","type":"address","internalType":"address"}],"stateMutability":"view"},{"type":"function","name":"getMetadata","inputs":[{"name":"tokenId","type":"uint256","internalType":"uint256"}],"outputs":[{"name":"","type":"tuple","internalType":"struct NFTManager.NFTMetadata","components":[{"name":"name","type":"string","internalType":"string"},{"name":"description","type":"string","internalType":"string"},{"name":"image","type":"string","internalType":"string"},{"name":"royaltyBps","type":"uint96","internalType":"uint96"},{"name":"royaltyReceiver","type":"address","internalType":"address"},{"name":"usageLimit","type":"uint256","internalType":"uint256"}]}],"stateMutability":"view"},{"type":"function","name":"initialize","inputs":[{"name":"name_","type":"string","internalType":"string"},{"name":"symbol_","type":"string","internalType":"string"},{"name":"maxSupply_","type":"uint256","internalType":"uint256"},{"name":"baseURI_","type":"string","internalType":"string"},{"name":"_initialOwner","type":"address","internalType":"address"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"isApprovedForAll","inputs":[{"name":"owner","type":"address","internalType":"address"},{"name":"operator","type":"address","internalType":"address"}],"outputs":[{"name":"","type":"bool","internalType":"bool"}],"stateMutability":"view"},{"type":"function","name":"isEditer","inputs":[{"name":"","type":"address","internalType":"address"}],"outputs":[{"name":"","type":"bool","internalType":"bool"}],"stateMutability":"view"},{"type":"function","name":"isMaster","inputs":[{"name":"","type":"uint256","internalType":"uint256"}],"outputs":[{"name":"","type":"bool","internalType":"bool"}],"stateMutability":"view"},{"type":"function","name":"isPrintExist","inputs":[{"name":"","type":"uint256","internalType":"uint256"},{"name":"","type":"uint256","internalType":"uint256"}],"outputs":[{"name":"","type":"bool","internalType":"bool"}],"stateMutability":"view"},{"type":"function","name":"isWhiteListed","inputs":[{"name":"","type":"address","internalType":"address"}],"outputs":[{"name":"","type":"bool","internalType":"bool"}],"stateMutability":"view"},{"type":"function","name":"lockTransfer","inputs":[{"name":"tokenId","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"maxSupply","inputs":[],"outputs":[{"name":"","type":"uint256","internalType":"uint256"}],"stateMutability":"view"},{"type":"function","name":"metadata","inputs":[{"name":"","type":"uint256","internalType":"uint256"}],"outputs":[{"name":"name","type":"string","internalType":"string"},{"name":"description","type":"string","internalType":"string"},{"name":"image","type":"string","internalType":"string"},{"name":"royaltyBps","type":"uint96","internalType":"uint96"},{"name":"royaltyReceiver","type":"address","internalType":"address"},{"name":"usageLimit","type":"uint256","internalType":"uint256"}],"stateMutability":"view"},{"type":"function","name":"mint","inputs":[{"name":"to","type":"address","internalType":"address"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"mintBatch","inputs":[{"name":"to","type":"address","internalType":"address"},{"name":"amount","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"mintBatchPrintEditionByOrder","inputs":[{"name":"to","type":"address","internalType":"address"},{"name":"amount","type":"uint256","internalType":"uint256"},{"name":"masterId","type":"uint256","internalType":"uint256"},{"name":"startingPrintNumber","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"mintBatchPrintEditionRandomMasters","inputs":[{"name":"to","type":"address","internalType":"address"},{"name":"masterIds","type":"uint256[]","internalType":"uint256[]"},{"name":"totalAmount","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"mintMaster","inputs":[{"name":"to","type":"address","internalType":"address"},{"name":"md","type":"tuple","internalType":"struct NFTManager.NFTMetadata","components":[{"name":"name","type":"string","internalType":"string"},{"name":"description","type":"string","internalType":"string"},{"name":"image","type":"string","internalType":"string"},{"name":"royaltyBps","type":"uint96","internalType":"uint96"},{"name":"royaltyReceiver","type":"address","internalType":"address"},{"name":"usageLimit","type":"uint256","internalType":"uint256"}]}],"outputs":[{"name":"","type":"uint256","internalType":"uint256"}],"stateMutability":"nonpayable"},{"type":"function","name":"mintPrintEdition","inputs":[{"name":"to","type":"address","internalType":"address"},{"name":"masterId","type":"uint256","internalType":"uint256"},{"name":"printNumber","type":"uint256","internalType":"uint256"}],"outputs":[{"name":"","type":"uint256","internalType":"uint256"}],"stateMutability":"nonpayable"},{"type":"function","name":"name","inputs":[],"outputs":[{"name":"","type":"string","internalType":"string"}],"stateMutability":"view"},{"type":"function","name":"nextTokenId","inputs":[],"outputs":[{"name":"","type":"uint256","internalType":"uint256"}],"stateMutability":"view"},{"type":"function","name":"owner","inputs":[],"outputs":[{"name":"","type":"address","internalType":"address"}],"stateMutability":"view"},{"type":"function","name":"ownerOf","inputs":[{"name":"tokenId","type":"uint256","internalType":"uint256"}],"outputs":[{"name":"","type":"address","internalType":"address"}],"stateMutability":"view"},{"type":"function","name":"pause","inputs":[],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"paused","inputs":[],"outputs":[{"name":"","type":"bool","internalType":"bool"}],"stateMutability":"view"},{"type":"function","name":"printEditionNumber","inputs":[{"name":"","type":"uint256","internalType":"uint256"}],"outputs":[{"name":"","type":"uint256","internalType":"uint256"}],"stateMutability":"view"},{"type":"function","name":"remainingUses","inputs":[{"name":"","type":"uint256","internalType":"uint256"}],"outputs":[{"name":"","type":"uint256","internalType":"uint256"}],"stateMutability":"view"},{"type":"function","name":"renounceOwnership","inputs":[],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"royaltyInfo","inputs":[{"name":"tokenId","type":"uint256","internalType":"uint256"},{"name":"salePrice","type":"uint256","internalType":"uint256"}],"outputs":[{"name":"receiver","type":"address","internalType":"address"},{"name":"royaltyAmount","type":"uint256","internalType":"uint256"}],"stateMutability":"view"},{"type":"function","name":"safeTransferFrom","inputs":[{"name":"from","type":"address","internalType":"address"},{"name":"to","type":"address","internalType":"address"},{"name":"tokenId","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"safeTransferFrom","inputs":[{"name":"from","type":"address","internalType":"address"},{"name":"to","type":"address","internalType":"address"},{"name":"tokenId","type":"uint256","internalType":"uint256"},{"name":"data","type":"bytes","internalType":"bytes"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"setApprovalForAll","inputs":[{"name":"operator","type":"address","internalType":"address"},{"name":"approved","type":"bool","internalType":"bool"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"setBaseURI","inputs":[{"name":"_uri","type":"string","internalType":"string"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"setEditer","inputs":[{"name":"operator","type":"address","internalType":"address"},{"name":"approved","type":"bool","internalType":"bool"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"setMaxSupply","inputs":[{"name":"maxSupply_","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"setRoyaltyInfo","inputs":[{"name":"tokenId","type":"uint256","internalType":"uint256"},{"name":"receiver","type":"address","internalType":"address"},{"name":"royaltyBps","type":"uint96","internalType":"uint96"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"setWhiteList","inputs":[{"name":"operator","type":"address","internalType":"address"},{"name":"approved","type":"bool","internalType":"bool"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"supportsInterface","inputs":[{"name":"interfaceId","type":"bytes4","internalType":"bytes4"}],"outputs":[{"name":"","type":"bool","internalType":"bool"}],"stateMutability":"view"},{"type":"function","name":"symbol","inputs":[],"outputs":[{"name":"","type":"string","internalType":"string"}],"stateMutability":"view"},{"type":"function","name":"tokenURI","inputs":[{"name":"tokenId","type":"uint256","internalType":"uint256"}],"outputs":[{"name":"","type":"string","internalType":"string"}],"stateMutability":"view"},{"type":"function","name":"tokenURL","inputs":[{"name":"tokenId","type":"uint256","internalType":"uint256"}],"outputs":[{"name":"","type":"string","internalType":"string"}],"stateMutability":"view"},{"type":"function","name":"transferFrom","inputs":[{"name":"from","type":"address","internalType":"address"},{"name":"to","type":"address","internalType":"address"},{"name":"tokenId","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"transferLocked","inputs":[{"name":"","type":"uint256","internalType":"uint256"}],"outputs":[{"name":"","type":"bool","internalType":"bool"}],"stateMutability":"view"},{"type":"function","name":"transferOwnership","inputs":[{"name":"newOwner","type":"address","internalType":"address"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"unlockTransfer","inputs":[{"name":"tokenId","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"unpause","inputs":[],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"useNFT","inputs":[{"name":"tokenId","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"event","name":"Approval","inputs":[{"name":"owner","type":"address","indexed":true,"internalType":"address"},{"name":"approved","type":"address","indexed":true,"internalType":"address"},{"name":"tokenId","type":"uint256","indexed":true,"internalType":"uint256"}],"anonymous":false},{"type":"event","name":"ApprovalForAll","inputs":[{"name":"owner","type":"address","indexed":true,"internalType":"address"},{"name":"operator","type":"address","indexed":true,"internalType":"address"},{"name":"approved","type":"bool","indexed":false,"internalType":"bool"}],"anonymous":false},{"type":"event","name":"BatchMetadataUpdate","inputs":[{"name":"_fromTokenId","type":"uint256","indexed":false,"internalType":"uint256"},{"name":"_toTokenId","type":"uint256","indexed":false,"internalType":"uint256"}],"anonymous":false},{"type":"event","name":"Initialized","inputs":[{"name":"version","type":"uint64","indexed":false,"internalType":"uint64"}],"anonymous":false},{"type":"event","name":"MetadataUpdate","inputs":[{"name":"_tokenId","type":"uint256","indexed":false,"internalType":"uint256"}],"anonymous":false},{"type":"event","name":"MintedNFT","inputs":[{"name":"to","type":"address","indexed":true,"internalType":"address"},{"name":"tokenId","type":"uint256","indexed":false,"internalType":"uint256"},{"name":"masterId","type":"uint256","indexed":false,"internalType":"uint256"},{"name":"printNumber","type":"uint256","indexed":false,"internalType":"uint256"},{"name":"usageLimit","type":"uint256","indexed":false,"internalType":"uint256"}],"anonymous":false},{"type":"event","name":"NFTUsed","inputs":[{"name":"tokenID","type":"uint256","indexed":false,"internalType":"uint256"},{"name":"remainingUses","type":"uint256","indexed":false,"internalType":"uint256"},{"name":"timestamp","type":"uint256","indexed":false,"internalType":"uint256"}],"anonymous":false},{"type":"event","name":"OwnershipTransferred","inputs":[{"name":"previousOwner","type":"address","indexed":true,"internalType":"address"},{"name":"newOwner","type":"address","indexed":true,"internalType":"address"}],"anonymous":false},{"type":"event","name":"Paused","inputs":[{"name":"account","type":"address","indexed":false,"internalType":"address"}],"anonymous":false},{"type":"event","name":"Received","inputs":[{"name":"sender","type":"address","indexed":true,"internalType":"address"},{"name":"amount","type":"uint256","indexed":false,"internalType":"uint256"}],"anonymous":false},{"type":"event","name":"Transfer","inputs":[{"name":"from","type":"address","indexed":true,"internalType":"address"},{"name":"to","type":"address","indexed":true,"internalType":"address"},{"name":"tokenId","type":"uint256","indexed":true,"internalType":"uint256"}],"anonymous":false},{"type":"event","name":"Unpaused","inputs":[{"name":"account","type":"address","indexed":false,"internalType":"address"}],"anonymous":false},{"type":"error","name":"ERC721IncorrectOwner","inputs":[{"name":"sender","type":"address","internalType":"address"},{"name":"tokenId","type":"uint256","internalType":"uint256"},{"name":"owner","type":"address","internalType":"address"}]},{"type":"error","name":"ERC721InsufficientApproval","inputs":[{"name":"operator","type":"address","internalType":"address"},{"name":"tokenId","type":"uint256","internalType":"uint256"}]},{"type":"error","name":"ERC721InvalidApprover","inputs":[{"name":"approver","type":"address","internalType":"address"}]},{"type":"error","name":"ERC721InvalidOperator","inputs":[{"name":"operator","type":"address","internalType":"address"}]},{"type":"error","name":"ERC721InvalidOwner","inputs":[{"name":"owner","type":"address","internalType":"address"}]},{"type":"error","name":"ERC721InvalidReceiver","inputs":[{"name":"receiver","type":"address","internalType":"address"}]},{"type":"error","name":"ERC721InvalidSender","inputs":[{"name":"sender","type":"address","internalType":"address"}]},{"type":"error","name":"ERC721NonexistentToken","inputs":[{"name":"tokenId","type":"uint256","internalType":"uint256"}]},{"type":"error","name":"EnforcedPause","inputs":[]},{"type":"error","name":"ExpectedPause","inputs":[]},{"type":"error","name":"InvalidInitialization","inputs":[]},{"type":"error","name":"NotInitializing","inputs":[]},{"type":"error","name":"OwnableInvalidOwner","inputs":[{"name":"owner","type":"address","internalType":"address"}]},{"type":"error","name":"OwnableUnauthorizedAccount","inputs":[{"name":"account","type":"address","internalType":"address"}]},{"type":"error","name":"ReentrancyGuardReentrantCall","inputs":[]}]`
	AuctionAbi       = `[{"type":"constructor","inputs":[],"stateMutability":"nonpayable"},{"type":"receive","stateMutability":"payable"},{"type":"function","name":"auctionCount","inputs":[],"outputs":[{"name":"","type":"uint256","internalType":"uint256"}],"stateMutability":"view"},{"type":"function","name":"auctions","inputs":[{"name":"","type":"uint256","internalType":"uint256"}],"outputs":[{"name":"seller","type":"address","internalType":"address"},{"name":"nftCollection","type":"address","internalType":"address"},{"name":"tokenId","type":"uint256","internalType":"uint256"},{"name":"currency","type":"address","internalType":"address"},{"name":"minBid","type":"uint256","internalType":"uint256"},{"name":"endTime","type":"uint256","internalType":"uint256"},{"name":"settled","type":"bool","internalType":"bool"},{"name":"highestBidder","type":"address","internalType":"address"},{"name":"highestBid","type":"uint256","internalType":"uint256"}],"stateMutability":"view"},{"type":"function","name":"createAuction","inputs":[{"name":"_nftCollection","type":"address","internalType":"address"},{"name":"_tokenId","type":"uint256","internalType":"uint256"},{"name":"_currency","type":"address","internalType":"address"},{"name":"_minBid","type":"uint256","internalType":"uint256"},{"name":"_duration","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"initialize","inputs":[{"name":"_initialOwner","type":"address","internalType":"address"},{"name":"_perFee","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"onERC721Received","inputs":[{"name":"","type":"address","internalType":"address"},{"name":"","type":"address","internalType":"address"},{"name":"","type":"uint256","internalType":"uint256"},{"name":"","type":"bytes","internalType":"bytes"}],"outputs":[{"name":"","type":"bytes4","internalType":"bytes4"}],"stateMutability":"nonpayable"},{"type":"function","name":"owner","inputs":[],"outputs":[{"name":"","type":"address","internalType":"address"}],"stateMutability":"view"},{"type":"function","name":"pause","inputs":[],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"paused","inputs":[],"outputs":[{"name":"","type":"bool","internalType":"bool"}],"stateMutability":"view"},{"type":"function","name":"pendingReturns","inputs":[{"name":"","type":"uint256","internalType":"uint256"},{"name":"","type":"address","internalType":"address"}],"outputs":[{"name":"","type":"uint256","internalType":"uint256"}],"stateMutability":"view"},{"type":"function","name":"perFee","inputs":[],"outputs":[{"name":"","type":"uint256","internalType":"uint256"}],"stateMutability":"view"},{"type":"function","name":"placeBid","inputs":[{"name":"_auctionId","type":"uint256","internalType":"uint256"},{"name":"_amount","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"payable"},{"type":"function","name":"renounceOwnership","inputs":[],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"setPerFee","inputs":[{"name":"_perFee","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"settleAuction","inputs":[{"name":"_auctionId","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"transferOwnership","inputs":[{"name":"newOwner","type":"address","internalType":"address"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"unpause","inputs":[],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"withdraw","inputs":[{"name":"_auctionId","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"withdrawERC20","inputs":[{"name":"recipient","type":"address","internalType":"address"},{"name":"token","type":"address","internalType":"address"},{"name":"amount","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"function","name":"withdrawETH","inputs":[{"name":"recipient","type":"address","internalType":"address"},{"name":"amount","type":"uint256","internalType":"uint256"}],"outputs":[],"stateMutability":"nonpayable"},{"type":"event","name":"AuctionCreated","inputs":[{"name":"auctionId","type":"uint256","indexed":false,"internalType":"uint256"},{"name":"seller","type":"address","indexed":false,"internalType":"address"},{"name":"nftCollection","type":"address","indexed":false,"internalType":"address"},{"name":"tokenId","type":"uint256","indexed":false,"internalType":"uint256"},{"name":"minBid","type":"uint256","indexed":false,"internalType":"uint256"},{"name":"endTime","type":"uint256","indexed":false,"internalType":"uint256"},{"name":"currency","type":"address","indexed":false,"internalType":"address"}],"anonymous":false},{"type":"event","name":"AuctionPerFeeSet","inputs":[{"name":"oldPerFee","type":"uint256","indexed":false,"internalType":"uint256"},{"name":"newPerFee","type":"uint256","indexed":false,"internalType":"uint256"}],"anonymous":false},{"type":"event","name":"AuctionSettled","inputs":[{"name":"auctionId","type":"uint256","indexed":false,"internalType":"uint256"},{"name":"winner","type":"address","indexed":false,"internalType":"address"},{"name":"amount","type":"uint256","indexed":false,"internalType":"uint256"}],"anonymous":false},{"type":"event","name":"BidPlaced","inputs":[{"name":"auctionId","type":"uint256","indexed":false,"internalType":"uint256"},{"name":"bidder","type":"address","indexed":false,"internalType":"address"},{"name":"amount","type":"uint256","indexed":false,"internalType":"uint256"}],"anonymous":false},{"type":"event","name":"Initialized","inputs":[{"name":"version","type":"uint64","indexed":false,"internalType":"uint64"}],"anonymous":false},{"type":"event","name":"LogWithdrawERC20","inputs":[{"name":"recipient","type":"address","indexed":false,"internalType":"address"},{"name":"token","type":"address","indexed":false,"internalType":"address"},{"name":"amount","type":"uint256","indexed":false,"internalType":"uint256"}],"anonymous":false},{"type":"event","name":"LogWithdrawETH","inputs":[{"name":"recipient","type":"address","indexed":false,"internalType":"address"},{"name":"amount","type":"uint256","indexed":false,"internalType":"uint256"}],"anonymous":false},{"type":"event","name":"OwnershipTransferred","inputs":[{"name":"previousOwner","type":"address","indexed":true,"internalType":"address"},{"name":"newOwner","type":"address","indexed":true,"internalType":"address"}],"anonymous":false},{"type":"event","name":"Paused","inputs":[{"name":"account","type":"address","indexed":false,"internalType":"address"}],"anonymous":false},{"type":"event","name":"Unpaused","inputs":[{"name":"account","type":"address","indexed":false,"internalType":"address"}],"anonymous":false},{"type":"error","name":"EnforcedPause","inputs":[]},{"type":"error","name":"ExpectedPause","inputs":[]},{"type":"error","name":"InvalidInitialization","inputs":[]},{"type":"error","name":"NotInitializing","inputs":[]},{"type":"error","name":"OwnableInvalidOwner","inputs":[{"name":"owner","type":"address","internalType":"address"}]},{"type":"error","name":"OwnableUnauthorizedAccount","inputs":[{"name":"account","type":"address","internalType":"address"}]},{"type":"error","name":"ReentrancyGuardReentrantCall","inputs":[]},{"type":"error","name":"SafeERC20FailedOperation","inputs":[{"name":"token","type":"address","internalType":"address"}]}]`
	FixForCollection = 0
	FixForItem       = 1
	List             = 0
	Bid              = 1

	HexPrefix   = "0x"
	ZeroAddress = "0x0000000000000000000000000000000000000000"
)

type Order struct {
	Side     uint8
	SaleKind uint8
	Maker    common.Address
	Nft      struct {
		TokenId        *big.Int
		CollectionAddr common.Address
		Amount         *big.Int
	}
	Price    *big.Int
	Currency common.Address
	Expiry   uint64
	Salt     uint64
}

type Service struct {
	ctx              context.Context
	cfg              *config.Config
	db               *gorm.DB
	kv               *xkv.Store
	orderManager     *ordermanager.OrderManager
	chainClient      chainclient.ChainClient
	chainId          int64
	chain            string
	parsedNFTAbi     abi.ABI
	parsedAuctionAbi abi.ABI
}

var MultiChainMaxBlockDifference = map[string]uint64{
	"eth":        1,
	"optimism":   2,
	"starknet":   1,
	"arbitrum":   2,
	"base":       2,
	"zksync-era": 2,
	"roothash":   1,
}

func New(ctx context.Context, cfg *config.Config, db *gorm.DB, xkv *xkv.Store, chainClient chainclient.ChainClient, chainId int64, chain string, orderManager *ordermanager.OrderManager) *Service {
	parsedNFTAbi, _ := abi.JSON(strings.NewReader(NftManagerAbi)) // 通过ABI实例化
	parsedAuctionAbi, _ := abi.JSON(strings.NewReader(AuctionAbi))
	return &Service{
		ctx:              ctx,
		cfg:              cfg,
		db:               db,
		kv:               xkv,
		chainClient:      chainClient,
		orderManager:     orderManager,
		chain:            chain,
		chainId:          chainId,
		parsedNFTAbi:     parsedNFTAbi,
		parsedAuctionAbi: parsedAuctionAbi,
	}
}

func (s *Service) Start() {
	threading.GoSafe(s.SyncOrderBookEventLoop)
}

func (s *Service) SyncOrderBookEventLoop() {
	var indexedStatus base.IndexedStatus
	var lastSyncBlock uint64

	if err := s.db.WithContext(s.ctx).Table(base.IndexedStatusTableName()).
		Where("chain_id = ? and index_type = ?", s.chainId, EventIndexType).
		First(&indexedStatus).Error; err != nil {
		xzap.WithContext(s.ctx).Error("failed on get listing index status",
			zap.Error(err))
		xzap.WithContext(s.ctx).Info("index start with the startingHeight in cfg")
		lastSyncBlock = s.cfg.ContractCfg.StartingHeight
	} else {
		lastSyncBlock = uint64(indexedStatus.LastIndexedBlock) // 数据库中没有记录，从配置高度开始索引
	}

	for {
		select {
		case <-s.ctx.Done():
			xzap.WithContext(s.ctx).Info("SyncOrderBookEventLoop stopped due to context cancellation")
			return
		default:
		}

		currentBlockNum, err := s.chainClient.BlockNumber() // 以轮询的方式获取当前区块高度
		if err != nil {
			xzap.WithContext(s.ctx).Error("failed on get current block number", zap.Error(err))
			time.Sleep(SleepInterval * time.Second)
			continue
		}

		if lastSyncBlock > currentBlockNum-MultiChainMaxBlockDifference[s.chain] { // 如果上次同步的区块高度大于当前区块高度，等待一段时间后再次轮询
			time.Sleep(SleepInterval * time.Second)
			continue
		}

		startBlock := lastSyncBlock
		endBlock := startBlock + SyncBlockPeriod
		if endBlock > currentBlockNum-MultiChainMaxBlockDifference[s.chain] { // 如果结束区块高度大于当前区块高度，将结束区块高度设置为当前区块高度
			endBlock = currentBlockNum - MultiChainMaxBlockDifference[s.chain]
		}

		query := types.FilterQuery{ // 构造query参数
			FromBlock: new(big.Int).SetUint64(startBlock),
			ToBlock:   new(big.Int).SetUint64(endBlock),
			Addresses: []string{s.cfg.ContractCfg.NFTManagerAddress, s.cfg.ContractCfg.AuctionAddress},
		}

		// 获取区块头

		logs, err := s.chainClient.FilterLogs(s.ctx, query) // 同时获取多个（SyncBlockPeriod）区块的日志
		if err != nil {
			xzap.WithContext(s.ctx).Error("failed on get log", zap.Error(err))
			time.Sleep(SleepInterval * time.Second)
			continue
		}
		if len(logs) == 0 {
			lastSyncBlock = endBlock + 1
			xzap.WithContext(s.ctx).Info(fmt.Sprintf("no orderbook event found from block %d to %d", startBlock, endBlock))
			// 更新最后同步的区块高度
			if err := s.db.WithContext(s.ctx).Table(base.IndexedStatusTableName()).
				Where("chain_id = ? and index_type = ?", s.chainId, EventIndexType).
				Update("last_indexed_block", lastSyncBlock).Error; err != nil {
				xzap.WithContext(s.ctx).Error("failed on update orderbook event sync block number",
					zap.Error(err))
				time.Sleep(SleepInterval * time.Second)
				continue
			}
			continue
		}

		// 存储区块和日志

		err = s.db.WithContext(s.ctx).Transaction(func(tx *gorm.DB) error {
			for _, log := range logs { // 遍历日志，根据不同的topic处理不同的事件
				ethLog := log.(ethereumTypes.Log)
				switch ethLog.Topics[0].String() {
				case s.parsedNFTAbi.Events["MintedNFT"].ID.String(): // 监听到nft铸造
					err := s.handleMintedNFTEvent(ethLog, tx)
					if err != nil {
						return err
					}
				case s.parsedNFTAbi.Events["NFTUsed"].ID.String(): // 监听到nft核销
					err := s.handleNFTUsed(ethLog, tx)
					if err != nil {
						return err
					}
				case s.parsedAuctionAbi.Events["AuctionCreated"].ID.String(): // 监听到拍卖创建
					err := s.handleAuctionCreated(ethLog, tx)
					if err != nil {
						return err
					}
				case s.parsedAuctionAbi.Events["BidPlaced"].ID.String(): // 监听到竞价拍卖
					err := s.handleBidPlaced(ethLog, tx)
					if err != nil {
						return err
					}
				case s.parsedAuctionAbi.Events["AuctionSettled"].ID.String(): // 监听到拍卖结算
					err := s.handleAuctionSettled(ethLog, tx)
					if err != nil {
						return err
					}
				default:
				}
			}

			lastSyncBlock = endBlock + 1 // 更新最后同步的区块高度
			if err := tx.Table(base.IndexedStatusTableName()).
				Where("chain_id = ? and index_type = ?", s.chainId, EventIndexType).
				Update("last_indexed_block", lastSyncBlock).Error; err != nil {
				xzap.WithContext(s.ctx).Error("failed on update orderbook event sync block number",
					zap.Error(err))
				return err
			}

			return nil
		})
		if err != nil {
			xzap.WithContext(s.ctx).Error("failed to process event", zap.Error(err))
			time.Sleep(SleepInterval * time.Second)
			continue
		}

		xzap.WithContext(s.ctx).Info("sync orderbook event ...",
			zap.Uint64("start_block", startBlock),
			zap.Uint64("end_block", endBlock))
	}
}

// 处理NFT创建事件
func (s *Service) handleMintedNFTEvent(log ethereumTypes.Log, tx *gorm.DB) error {
	var mintedNFTEvent struct {
		TokenId     *big.Int
		MasterId    *big.Int
		PrintNumber *big.Int
		UsageLimit  *big.Int
	}
	// 打印 ABI 里注册的所有事件名
	// for name := range s.parsedNFTAbi.Events {
	// 	xzap.WithContext(s.ctx).Info("ABI registered event", zap.String("event", name))
	// }

	// 打印当前日志原始内容（重点是 data）
	// xzap.WithContext(s.ctx).Info("Raw MintedNFT log data",
	// 	zap.String("txHash", log.TxHash.Hex()),
	// 	zap.Uint64("blockNumber", log.BlockNumber),
	// 	zap.String("data", fmt.Sprintf("0x%x", log.Data)),
	// 	zap.Int("topics_len", len(log.Topics)))

	// Unpack data
	err := s.parsedNFTAbi.UnpackIntoInterface(&mintedNFTEvent, "MintedNFT", log.Data) // 通过ABI解析日志数据
	if err != nil {
		xzap.WithContext(s.ctx).Error("Error unpacking MintedNFT event:", zap.Error(err))
		return err
	}
	// Extract indexed fields from topics
	to := common.HexToAddress(log.Topics[1].Hex())

	blockTime, err := s.chainClient.BlockTimeByNumber(s.ctx, big.NewInt(int64(log.BlockNumber)))
	if err != nil {
		xzap.WithContext(s.ctx).Error("failed to get block time", zap.Error(err))
		return err
	}

	// ===  组装 Item 数据结构（multi.Item 对应 ob_nft_item） ===
	newItem := multi.Item{
		ChainId:           s.cfg.ChainCfg.ID,                                        // 当前链ID
		CollectionAddress: strings.ToLower(log.Address.Hex()),                       // 事件来源合约地址
		TokenId:           mintedNFTEvent.TokenId.String(),                          // tokenId
		Name:              fmt.Sprintf("NFT #%s", mintedNFTEvent.TokenId),           // 名称可自定义
		Owner:             to.Hex(),                                                 // 当前持有人
		Creator:           to.Hex(),                                                 // 初始创建者
		Supply:            1,                                                        // 默认1份，可根据业务调整
		IsMaster:          mintedNFTEvent.MasterId.Cmp(mintedNFTEvent.TokenId) == 0, // 如果 MasterID=0，则说明是 Master NFT
		PrintNumber:       int(mintedNFTEvent.PrintNumber.Int64()),                  // Print Edition 编号
		FromMaster:        mintedNFTEvent.MasterId.Int64(),                          // 来源 Master ID
		UsageLimit:        int(mintedNFTEvent.UsageLimit.Int64()),                   // 初始可用次数
		RemainingUses:     int(mintedNFTEvent.UsageLimit.Int64()),                   // 剩余可用次数
		TransferLocked:    false,                                                    // 默认可转移
		TxHash:            log.TxHash.Hex(),                                         // 铸造交易哈希
		BlockNumber:       int64(log.BlockNumber),                                   // 区块高度
		CreateTime:        int64(blockTime),
		UpdateTime:        time.Now().UnixMilli(),
	}

	if err := tx.Table(multi.ItemTableName(s.chain)).Clauses(clause.OnConflict{
		DoNothing: true,
	}).Create(&newItem).Error; err != nil { // 将订单信息存入数据库
		xzap.WithContext(s.ctx).Error("failed on create new order",
			zap.Error(err))
		return err
	}

	return nil
}

// 处理NFT核销事件
func (s *Service) handleNFTUsed(log ethereumTypes.Log, tx *gorm.DB) error {
	var event struct {
		TokenID       *big.Int
		RemainingUses *big.Int
		EventTime     *big.Int // 你在合约事件中新增的字段
	}

	err := s.parsedNFTAbi.UnpackIntoInterface(&event, "NFTUsed", log.Data)
	if err != nil {
		xzap.WithContext(s.ctx).Error("Error unpacking LogMatch event:", zap.Error(err))
		return err
	}

	xzap.WithContext(s.ctx).Info("NFTUsed event received",
		zap.String("collection", log.Address.Hex()),
		zap.String("tokenId", event.TokenID.String()),
		zap.String("remainingUses", event.RemainingUses.String()),
	)

	if err := tx.Table(multi.ItemTableName(s.chain)).
		Where("collection_address = ? AND token_id = ?", log.Address.Hex(), event.TokenID.String()).
		Update("remaining_uses", int(event.RemainingUses.Int64())).Error; err != nil {
		xzap.WithContext(s.ctx).Error("failed to update remaining_uses in DB",
			zap.String("token_id", event.TokenID.String()),
			zap.Error(err),
		)
		return err
	}
	xzap.WithContext(s.ctx).Info("updated NFT remaining_uses successfully",
		zap.String("token_id", event.TokenID.String()),
		zap.String("remaining_uses", event.RemainingUses.String()),
	)

	var usageLimit int64
	if err := tx.Table(multi.ItemTableName(s.chain)).
		Select("usage_limit").
		Where("collection_address = ? AND token_id = ?", log.Address.Hex(), event.TokenID.String()).
		Scan(&usageLimit).Error; err != nil {
		xzap.WithContext(s.ctx).Warn("failed to fetch usage_limit from ob_item",
			zap.String("token_id", event.TokenID.String()),
			zap.Error(err),
		)
	}

	record := multi.NFTUsageRecord{
		ChainID:           s.chainId,
		CollectionAddress: log.Address.Hex(),
		TokenID:           event.TokenID.String(),
		UsageLimit:        usageLimit,
		RemainingUses:     event.RemainingUses.Int64(),
		EventTime:         event.EventTime.Int64(),
		BlockNumber:       int64(log.BlockNumber),
		CreateTime:        time.Now().Unix(),
	}

	if err := tx.Table(multi.NFTUsageRecordTableName(s.chain)).Create(&record).Error; err != nil {
		xzap.WithContext(s.ctx).Error("failed to insert NFT usage record",
			zap.String("token_id", event.TokenID.String()),
			zap.Error(err),
		)
		return err
	}
	xzap.WithContext(s.ctx).Info("NFT usage record inserted successfully",
		zap.String("collection", log.Address.Hex()),
		zap.String("token_id", event.TokenID.String()),
		zap.Int64("usage_limit", usageLimit),
		zap.String("remaining_uses", event.RemainingUses.String()),
		zap.Int64("event_time", event.EventTime.Int64()),
	)

	return nil
}

// 处理创建拍卖事件
func (s *Service) handleAuctionCreated(log ethereumTypes.Log, tx *gorm.DB) error {
	var event struct {
		AuctionId     *big.Int
		Seller        common.Address
		NftCollection common.Address
		TokenId       *big.Int
		MinBid        *big.Int
		EndTime       *big.Int
		Currency      common.Address
	}

	// Unpack data
	err := s.parsedAuctionAbi.UnpackIntoInterface(&event, "AuctionCreated", log.Data) // 通过ABI解析日志数据
	if err != nil {
		xzap.WithContext(s.ctx).Error("Error unpacking LogMake event:", zap.Error(err))
		return err
	}

	blockTime, err := s.chainClient.BlockTimeByNumber(s.ctx, big.NewInt(int64(log.BlockNumber)))
	if err != nil {
		xzap.WithContext(s.ctx).Error("failed to get block time", zap.Error(err))
		return err
	}

	auction := multi.Auction{
		ChainID:       s.cfg.ChainCfg.ID,
		AuctionID:     event.AuctionId.Int64(),
		Seller:        event.Seller.Hex(),
		NftCollection: event.NftCollection.Hex(),
		TokenID:       event.TokenId.String(),
		Currency:      event.Currency.Hex(),
		MinBid:        event.MinBid.String(),
		HighestBid:    "0",
		HighestBidder: "",
		EndTime:       event.EndTime.Int64(),
		Settled:       false,
		BlockNumber:   int64(log.BlockNumber),
		CreateTime:    int64(blockTime),
		UpdateTime:    int64(blockTime),
	}

	//  幂等性检查（防止重复插入）
	var existing multi.Auction
	if err := tx.Where("chain_id = ? AND auction_id = ?", auction.ChainID, auction.AuctionID).First(&existing).Error; err == nil {
		xzap.WithContext(s.ctx).Warn("auction already exists, skip insert",
			zap.Int64("auction_id", auction.AuctionID),
			zap.String("seller", auction.Seller))
		return nil
	}

	if err := tx.Table(multi.AuctionTableName(s.chain)).Create(&auction).Error; err != nil {
		xzap.WithContext(s.ctx).Error("failed to insert auction record", zap.Error(err))
		return err
	}

	xzap.WithContext(s.ctx).Info("auction created and persisted",
		zap.Int64("auction_id", auction.AuctionID),
		zap.String("seller", auction.Seller),
		zap.String("collection", auction.NftCollection),
		zap.String("token_id", auction.TokenID),
		zap.String("min_bid", auction.MinBid),
		zap.String("currency", auction.Currency),
	)

	return nil
}

// 处理竞价事件
func (s *Service) handleBidPlaced(log ethereumTypes.Log, tx *gorm.DB) error {
	var event struct {
		AuctionId *big.Int
		Bidder    common.Address
		Amount    *big.Int
	}
	// Unpack data
	err := s.parsedAuctionAbi.UnpackIntoInterface(&event, "BidPlaced", log.Data)
	if err != nil {
		xzap.WithContext(s.ctx).Error("failed to unpack BidPlaced event", zap.Error(err))
		return err
	}
	blockTime, err := s.chainClient.BlockTimeByNumber(s.ctx, big.NewInt(int64(log.BlockNumber)))
	if err != nil {
		xzap.WithContext(s.ctx).Error("failed to get block time", zap.Error(err))
		return err
	}

	res := tx.Table(multi.AuctionTableName(s.chain)).
		Where("chain_id = ? AND auction_id = ?", s.chainId, event.AuctionId.Int64()).
		Updates(map[string]interface{}{
			"highest_bid":    event.Amount.String(),
			"highest_bidder": event.Bidder.Hex(),
			"update_time":    int64(blockTime),
			"block_number":   log.BlockNumber,
		})

	if res.Error != nil {
		xzap.WithContext(s.ctx).Error("failed to update auction highest bid",
			zap.Error(res.Error),
			zap.Int64("auction_id", event.AuctionId.Int64()),
			zap.String("bidder", event.Bidder.Hex()),
		)
		return res.Error
	}
	if res.RowsAffected == 0 {
		xzap.WithContext(s.ctx).Warn("no auction found to update for BidPlaced event",
			zap.Int64("auction_id", event.AuctionId.Int64()),
			zap.String("bidder", event.Bidder.Hex()),
		)
		return nil
	}
	xzap.WithContext(s.ctx).Info("auction bid updated",
		zap.Int64("auction_id", event.AuctionId.Int64()),
		zap.String("bidder", event.Bidder.Hex()),
		zap.String("amount", event.Amount.String()),
		zap.Int64("block_number", int64(log.BlockNumber)),
	)

	return nil

}

// 处理竞价结束事件
func (s *Service) handleAuctionSettled(log ethereumTypes.Log, tx *gorm.DB) error {
	var event struct {
		AuctionId *big.Int
		Winner    common.Address
		Amount    *big.Int
	}

	err := s.parsedAuctionAbi.UnpackIntoInterface(&event, "AuctionSettled", log.Data)
	if err != nil {
		xzap.WithContext(s.ctx).Error("failed to unpack AuctionSettled event", zap.Error(err))
		return err
	}

	blockTime, err := s.chainClient.BlockTimeByNumber(s.ctx, big.NewInt(int64(log.BlockNumber)))
	if err != nil {
		xzap.WithContext(s.ctx).Error("failed to get block time", zap.Error(err))
		return err
	}

	res := tx.Table(multi.AuctionTableName(s.chain)).
		Where("chain_id = ? AND auction_id = ?", s.chainId, event.AuctionId.Int64()).
		Updates(map[string]interface{}{
			"settled":        multi.Settled,
			"highest_bid":    event.Amount.String(),
			"highest_bidder": event.Winner.Hex(),
			"update_time":    int64(blockTime),
			"block_number":   log.BlockNumber,
		})

	if res.Error != nil {
		xzap.WithContext(s.ctx).Error("failed to update auction settlement",
			zap.Error(res.Error),
			zap.Int64("auction_id", event.AuctionId.Int64()),
			zap.String("winner", event.Winner.Hex()),
			zap.String("amount", event.Amount.String()),
		)
		return res.Error
	}

	if res.RowsAffected == 0 {
		xzap.WithContext(s.ctx).Warn("no auction found to settle",
			zap.Int64("auction_id", event.AuctionId.Int64()),
			zap.String("winner", event.Winner.Hex()),
		)
		return nil
	}

	//  打印日志
	xzap.WithContext(s.ctx).Info("auction settled",
		zap.Int64("auction_id", event.AuctionId.Int64()),
		zap.String("winner", event.Winner.Hex()),
		zap.String("amount", event.Amount.String()),
		zap.Int64("block_number", int64(log.BlockNumber)),
	)

	return nil

}
