package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"investment-tracker-br/pkg/logger"

	"github.com/redis/go-redis/v9"
)

type Redis struct {
	client *redis.Client
	logger *logger.Logger
}

type Config struct {
	Host     string
	Port     string
	Password string
	DB       int
}

// New cria um novo cliente Redis
func New(cfg Config, log *logger.Logger) (*Redis, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
		MinIdleConns: 5,
	})

	// Testar conexão
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("unable to connect to redis: %w", err)
	}

	log.Info("✅ Redis connection established")

	return &Redis{
		client: client,
		logger: log,
	}, nil
}

// Set armazena um valor com TTL
func (r *Redis) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	if err := r.client.Set(ctx, key, data, ttl).Err(); err != nil {
		return fmt.Errorf("failed to set cache: %w", err)
	}

	return nil
}

// Get recupera um valor do cache
func (r *Redis) Get(ctx context.Context, key string, dest interface{}) error {
	data, err := r.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return ErrCacheMiss
		}
		return fmt.Errorf("failed to get cache: %w", err)
	}

	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("failed to unmarshal value: %w", err)
	}

	return nil
}

// Delete remove uma chave do cache
func (r *Redis) Delete(ctx context.Context, keys ...string) error {
	if err := r.client.Del(ctx, keys...).Err(); err != nil {
		return fmt.Errorf("failed to delete cache: %w", err)
	}
	return nil
}

// Exists verifica se uma chave existe
func (r *Redis) Exists(ctx context.Context, key string) (bool, error) {
	count, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check existence: %w", err)
	}
	return count > 0, nil
}

// Keys retorna todas as chaves que fazem match com o pattern
func (r *Redis) Keys(ctx context.Context, pattern string) ([]string, error) {
	keys, err := r.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get keys: %w", err)
	}
	return keys, nil
}

// FlushAll limpa todo o cache (use com cuidado!)
func (r *Redis) FlushAll(ctx context.Context) error {
	if err := r.client.FlushAll(ctx).Err(); err != nil {
		return fmt.Errorf("failed to flush cache: %w", err)
	}
	r.logger.Warn("⚠️  Redis FlushAll executed - all cache cleared")
	return nil
}

// Close fecha a conexão com o Redis
func (r *Redis) Close() error {
	r.logger.Info("Closing Redis connection...")
	return r.client.Close()
}

// Ping verifica se a conexão está ativa
func (r *Redis) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

// Stats retorna estatísticas do Redis
func (r *Redis) Stats() *redis.PoolStats {
	return r.client.PoolStats()
}

// ErrCacheMiss é retornado quando a chave não existe no cache
var ErrCacheMiss = fmt.Errorf("cache miss")
