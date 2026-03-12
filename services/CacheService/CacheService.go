package CacheService

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// ChunkSize : Veriler işlenirken kullanılan varsayılan maksimum parça boyutunu belirtir.
const ChunkSize = 1000

type CacheService struct {
	redi *redis.Client
}

func New(redi *redis.Client) *CacheService {
	return &CacheService{redi: redi}
}

// Delete : Belirtilen anahtarı önbellekten siler.
func (c *CacheService) Delete(key string) error {
	return c.redi.Del(context.Background(), key).Err()
}

// DeleteMultipleKeys: Verilen anahtarların tamamını Redis'ten siler.
func (c *CacheService) DeleteMultipleKeys(keys ...string) error {
	return c.redi.Del(context.Background(), keys...).Err()
}

// DeleteStartWithKeys deletes all keys in the cache that start with the given prefix.
// If the prefix is empty, the function returns without performing any action.
//
// Example usage:
//
//	cacheService := CacheService{redi: redisClient}
//	cacheService.DeleteStartWithKeys("prefix_")
func (c *CacheService) DeleteStartWithKeys(prefix string) {
	if prefix == "" {
		return
	}
	keys, _ := c.GetAllKeys()
	for _, key := range keys {
		if strings.HasPrefix(key, prefix) {
			_ = c.Delete(key)
		}
	}
}

// DeleteAll : Tüm önbellek verilerini temizler.
func (c *CacheService) DeleteAll() error {
	return c.redi.FlushAll(context.Background()).Err()
}

// Get : Verilen anahtar üzerinden Redis'ten değeri döner.
// @Summary Anahtar bazlı veri getirme
// @Description Belirtilen anahtar ile Redis'ten veri çeker
// @Tags Cache
// @Accept json
// @Produce json
// @Param key path string true "Anahtar"
// @Success 200 {string} string
// @Failure 400 {object} error
// @Router /cache/{key} [get]
func (s *CacheService) Get(key string) (string, error) {
	return s.redi.Get(context.Background(), key).Result()
}

// GetCacheKeyFromPath : Verilen bir path değerinden cache anahtarını üretir. En az iki bölge içermelidir.
func (c *CacheService) GetCacheKeyFromPath(path string) (string, error) {
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		return "", errors.New("path must contain at least 2 '/' character")
	}
	key := parts[0] + "_" + parts[1]
	return key, nil
}

// IsExists : Belirtilen anahtarın önbellekte mevcut olup olmadığını kontrol eder.
func (c *CacheService) IsExists(key string) (bool, error) {
	val, err := c.redi.Exists(context.Background(), key).Result()
	if err != nil {
		return false, err
	}
	return val > 0, nil
}

// GetAllKeys : Redis içinde mevcut olan tüm anahtarları döndürür.
func (c *CacheService) GetAllKeys() ([]string, error) {
	var cursor uint64
	var n int
	var keys []string

	for {
		var err error
		var ks []string
		ks, cursor, err = c.redi.Scan(context.Background(), cursor, "", 1000).Result()
		if err != nil {
			return keys, err
		}
		keys = append(keys, ks...)
		n += len(ks)

		if cursor == 0 {
			break
		}
	}

	return keys, nil
}

// SetWithExpireDuration : Anahtar-değer çiftini belirtilen süre boyunca geçerli olacak şekilde önbelleğe ekler.
func (c *CacheService) SetWithExpireDuration(key string, value any, duration time.Duration) error {
	return c.redi.SetEx(context.Background(), key, value, duration).Err()
}

// UpdateKeyValue : Cache'de belirtilen anahtarı verilen değer ile günceller ve mevcut TTL değerini korur.
func (c *CacheService) UpdateKeyValue(key string, value any) error {
	return c.redi.SetArgs(context.Background(), key, value, redis.SetArgs{
		KeepTTL: true,
	}).Err()
}

// ExtendTTL : Bir anahtarın mevcut son kullanma süresine (TTL) belirtilen cezayı ekler ve günceller.
func (c *CacheService) ExtendTTL(key string, penalty time.Duration) error {
	ctx := context.Background()

	// 1. Mevcut TTL'yi al
	ttl, err := c.redi.TTL(ctx, key).Result()
	if err != nil {
		return err
	}

	// 2. Eğer key yoksa ya da TTL yoksa (kalıcı key ise), işlem yapma
	if ttl <= 0 {
		return fmt.Errorf("key yok veya TTL sonsuz")
	}

	// 3. Yeni TTL hesapla
	newTTL := ttl + penalty

	// 4. TTL'yi güncelle
	return c.redi.Expire(ctx, key, newTTL).Err()
}

// SetMultipleKeyValues: Belirtilen anahtar-değer çiftlerini Redis'e toplu olarak kaydeder.
// Anahtar-değer çiftlerini belirli bir blok boyutunda (chunk size) toplu olarak işleyecek şekilde yönetir.
func (c *CacheService) SetMultipleKeyValues(keyValues map[string]any, bulkSize ...int) error {
	chunkSize := ChunkSize
	if len(bulkSize) > 0 {
		chunkSize = bulkSize[0]
	}
	chunkedKeyValues := make([]interface{}, 0, chunkSize*2)
	i := 0
	for key, value := range keyValues {
		chunkedKeyValues = append(chunkedKeyValues, key, value)
		i++
		if i == chunkSize {
			err := c.redi.MSet(context.Background(), chunkedKeyValues...).Err()
			if err != nil {
				return err
			}
			chunkedKeyValues = chunkedKeyValues[:0]
			i = 0
		}
	}
	if i > 0 {
		err := c.redi.MSet(context.Background(), chunkedKeyValues...).Err()
		if err != nil {
			return err
		}
	}
	return nil
}
