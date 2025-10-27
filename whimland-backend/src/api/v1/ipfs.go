package v1

import (
	"net/http"
	"os"

	"github.com/ProjectsTask/WhimLandBackend/src/service/v1"

	"github.com/gin-gonic/gin"
)

func UploadToIPFS(c *gin.Context) {
	file, fileHeader, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, Fail("missing file"))
		return
	}
	defer file.Close()

	pinata := service.NewPinataClient(
		os.Getenv("PINATA_API_KEY"),
		os.Getenv("PINATA_SECRET_API_KEY"),
	)

	url, err := pinata.UploadToIPFS(file, fileHeader)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Fail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, Success(gin.H{
		"image_url": url,
	}))
}
