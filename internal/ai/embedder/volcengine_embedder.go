package embedder

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/cloudwego/eino/components/embedding"
)

// VolcengineEmbedder 火山引擎多模态Embedding实现
type VolcengineEmbedder struct {
	apiKey  string
	baseURL string
	model   string
	client  *http.Client
	dim     int
}

// VolcengineEmbeddingConfig 火山引擎Embedding配置
type VolcengineEmbeddingConfig struct {
	APIKey  string
	BaseURL string
	Model   string
	Dim     int
}

// NewVolcengineEmbedder 创建火山引擎Embedder
func NewVolcengineEmbedder(ctx context.Context, config *VolcengineEmbeddingConfig) (embedding.Embedder, error) {
	if config == nil {
		return nil, fmt.Errorf("config is nil")
	}
	if config.Dim == 0 {
		config.Dim = 2048 // 默认2048维
	}

	return &VolcengineEmbedder{
		apiKey:  config.APIKey,
		baseURL: config.BaseURL,
		model:   config.Model,
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
		dim: config.Dim,
	}, nil
}

// EmbedStrings 实现embedding.Embedder接口
func (e *VolcengineEmbedder) EmbedStrings(ctx context.Context, texts []string, opts ...embedding.Option) ([][]float64, error) {
	if len(texts) == 0 {
		return nil, fmt.Errorf("texts is empty")
	}

	vectors := make([][]float64, len(texts))

	// 为每个文本单独调用API，因为火山引擎多模态API的批量处理逻辑
	for i, text := range texts {
		// 构建多模态请求格式
		inputs := []map[string]interface{}{
			{
				"type": "text",
				"text": text,
			},
		}

		requestBody := map[string]interface{}{
			"model": e.model,
			"input": inputs,
		}

		jsonData, err := json.Marshal(requestBody)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request: %w", err)
		}

		// 构建请求URL
		url := fmt.Sprintf("%s/embeddings/multimodal", e.baseURL)

		// 创建HTTP请求
		req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", e.apiKey))

		// 设置请求体
		req.Body = io.NopCloser(bytes.NewReader(jsonData))
		req.ContentLength = int64(len(jsonData))

		// 发送请求
		resp, err := e.client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("failed to send request for text[%d]: %w", i, err)
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("failed to read response for text[%d]: %w", i, err)
		}

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("API returned status %d for text[%d]: %s", resp.StatusCode, i, string(body))
		}

		// 解析响应
		var result struct {
			Data struct {
				Embedding []float64 `json:"embedding"`
			} `json:"data"`
		}

		if err := json.Unmarshal(body, &result); err != nil {
			return nil, fmt.Errorf("failed to parse response for text[%d]: %w", i, err)
		}

		// 验证向量维度
		if len(result.Data.Embedding) != e.dim {
			log.Printf("Warning: vector dimension mismatch for text[%d]. Expected %d, got %d", i, e.dim, len(result.Data.Embedding))
		}

		vectors[i] = result.Data.Embedding
	}

	return vectors, nil
}
