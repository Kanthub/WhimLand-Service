package router

import (
	"github.com/gin-gonic/gin"

	"github.com/ProjectsTask/EasySwapBackend/src/api/middleware"
	"github.com/ProjectsTask/EasySwapBackend/src/api/v1"
	"github.com/ProjectsTask/EasySwapBackend/src/service/svc"
)

func loadV1(r *gin.Engine, svcCtx *svc.ServerCtx) {
	apiV1 := r.Group("/api/v1")

	user := apiV1.Group("/user")
	{
		user.POST("/login", v1.UserLoginHandler(svcCtx))                       // login
		user.GET("/:address/login-message", v1.GetLoginMessageHandler(svcCtx)) // login msg
		user.GET("/:address/sig-status", v1.GetSigStatusHandler(svcCtx))       // sig status
	}

	// collections
	collections := apiV1.Group("/collections")
	{
		collections.GET("/ranking", middleware.CacheApi(svcCtx.KvStore, 60), v1.TopRankingHandler(svcCtx))
		collections.GET("/:address", v1.CollectionDetailHandler(svcCtx))
		collections.GET("/:address/bids", v1.CollectionBidsHandler(svcCtx))
		collections.GET("/:address/:token_id/bids", v1.CollectionItemBidsHandler(svcCtx))
		collections.GET("/:address/items", v1.CollectionItemsHandler(svcCtx))
		collections.GET("/:address/history-sales", v1.HistorySalesHandler(svcCtx))
		collections.GET("/:address/:token_id/image", middleware.CacheApi(svcCtx.KvStore, 60), v1.GetItemImageHandler(svcCtx))
		collections.GET("/:address/:token_id", v1.ItemDetailHandler(svcCtx))
		collections.GET("/:address/:token_id/traits", v1.ItemTraitsHandler(svcCtx))
		collections.GET("/:address/top-trait", v1.ItemTopTraitPriceHandler(svcCtx))
		collections.GET("/:address/:token_id/owner", v1.ItemOwnerHandler(svcCtx))
		collections.POST("/:address/:token_id/metadata", v1.ItemMetadataRefreshHandler(svcCtx))

		collections.GET("/:address/:token_id/listing", middleware.AuthMiddleWare(svcCtx.KvStore), v1.ItemListingHandler(svcCtx))
	}

	activities := apiV1.Group("/activities")
	{
		activities.GET("", v1.ActivityMultiChainHandler(svcCtx))
	}

	portfolio := apiV1.Group("/portfolio")
	{
		portfolio.GET("/collections", v1.UserMultiChainCollectionsHandler(svcCtx))
		portfolio.GET("/items", v1.UserMultiChainItemsHandler(svcCtx))
		portfolio.GET("/listings", v1.UserMultiChainListingsHandler(svcCtx))
		portfolio.GET("/bids", v1.UserMultiChainBidsHandler(svcCtx))
	}

	orders := apiV1.Group("/bid-orders")
	{
		orders.GET("", v1.OrderInfosHandler(svcCtx))
	}
}
