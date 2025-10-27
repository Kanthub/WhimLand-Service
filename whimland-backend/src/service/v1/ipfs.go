package service

import (
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"

	"github.com/go-resty/resty/v2"
)

type PinataClient struct {
	ApiKey    string
	SecretKey string
}

func NewPinataClient(apiKey, secretKey string) *PinataClient {
	return &PinataClient{ApiKey: apiKey, SecretKey: secretKey}
}

func (c *PinataClient) UploadToIPFS(file multipart.File, fileHeader *multipart.FileHeader) (string, error) {
	client := resty.New()

	resp, err := client.R().
		SetFileReader("file", fileHeader.Filename, file).
		SetHeader("pinata_api_key", c.ApiKey).
		SetHeader("pinata_secret_api_key", c.SecretKey).
		Post("https://api.pinata.cloud/pinning/pinFileToIPFS")

	if err != nil {
		return "", fmt.Errorf("failed to upload to Pinata: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return "", fmt.Errorf("pinata upload failed: %s", resp.String())
	}

	type PinataResp struct {
		IpfsHash  string `json:"IpfsHash"`
		PinSize   int64  `json:"PinSize"`
		Timestamp string `json:"Timestamp"`
	}

	var pinataResp PinataResp
	if err := json.Unmarshal(resp.Body(), &pinataResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	url := fmt.Sprintf("https://ipfs.io/ipfs/%s", pinataResp.IpfsHash)
	return url, nil
}
