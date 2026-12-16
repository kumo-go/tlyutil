package storage

import (
	"github.com/kumo-go/oss"
	"github.com/kumo-go/oss/turalyon"
)

func NewCasdoorStorageProvider(providerType string, clientId string, clientSecret string, region string, bucket string, endpoint string, cert string, content string) oss.StorageInterface {
	sp := turalyon.New(&turalyon.Config{
		clientId,
		clientSecret,
		endpoint,
		cert,
		region,
		content,
		bucket,
	})
	return sp
}
