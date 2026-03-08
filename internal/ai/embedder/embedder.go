package embedder

import (
	"context"
	"log"

	"github.com/cloudwego/eino/components/embedding"
	"github.com/gogf/gf/v2/frame/g"
)

// DoubaoEmbedding 创建豆包Embedding实例（使用火山引擎API）
func DoubaoEmbedding(ctx context.Context) (eb embedding.Embedder, err error) {
	model, err := g.Cfg().Get(ctx, "doubao_embedding_model.model")
	if err != nil {
		return nil, err
	}
	apiKey, err := g.Cfg().Get(ctx, "doubao_embedding_model.api_key")
	if err != nil {
		return nil, err
	}
	baseURL, err := g.Cfg().Get(ctx, "doubao_embedding_model.base_url")
	if err != nil {
		return nil, err
	}

	embedder, err := NewVolcengineEmbedder(ctx, &VolcengineEmbeddingConfig{
		APIKey:  apiKey.String(),
		BaseURL: baseURL.String(),
		Model:   model.String(),
		Dim:     2048, // 火山引擎 doubao-embedding-vision-250615 的向量维度
	})
	if err != nil {
		log.Printf("new volcengine embedder error: %v\n", err)
		return nil, err
	}
	return embedder, nil
}
