package indexer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	embedder2 "SuperBizAgent/internal/ai/embedder"
	"SuperBizAgent/utility/client"
	"SuperBizAgent/utility/common"

	"github.com/cloudwego/eino/components/embedding"
	"github.com/cloudwego/eino/components/indexer"
	"github.com/cloudwego/eino/schema"
	milvusclient "github.com/milvus-io/milvus-sdk-go/v2/client"
	"github.com/milvus-io/milvus-sdk-go/v2/entity"
)

// DirectMilvusIndexer 直接使用Milvus SDK的索引器
type DirectMilvusIndexer struct {
	cli     milvusclient.Client
	embeder embedding.Embedder
}

// NewDirectMilvusIndexer 创建直接索引器
func NewDirectMilvusIndexer(ctx context.Context) (indexer.Indexer, error) {
	log.Println("[NewDirectMilvusIndexer] 开始创建...")
	cli, err := client.NewMilvusClientWithRecreate(ctx, false)
	if err != nil {
		return nil, err
	}
	log.Println("[NewDirectMilvusIndexer] Milvus客户端创建成功")

	// 创建embedder
	emb, err := embedder2.DoubaoEmbedding(ctx)
	if err != nil {
		return nil, err
	}
	log.Println("[NewDirectMilvusIndexer] Embedder创建成功")

	return &DirectMilvusIndexer{
		cli:     cli,
		embeder: emb,
	}, nil
}

// Store 存储文档到Milvus
func (i *DirectMilvusIndexer) Store(ctx context.Context, docs []*schema.Document, opts ...indexer.Option) ([]string, error) {
	if len(docs) == 0 {
		return nil, nil
	}

	// 1. 生成embedding
	texts := make([]string, len(docs))
	for j, doc := range docs {
		texts[j] = doc.Content
	}

	embeddings, err := i.embeder.EmbedStrings(ctx, texts)
	if err != nil {
		return nil, fmt.Errorf("failed to generate embeddings: %w", err)
	}

	// 2. 准备数据
	ids := make([]string, len(docs))
	vectors := make([][]float32, len(docs))
	contents := make([]string, len(docs))
	metadatas := make([][]byte, len(docs))

	for j, doc := range docs {
		// 生成ID
		if doc.ID == "" {
			ids[j] = fmt.Sprintf("%d_%d", time.Now().UnixNano(), j)
		} else {
			ids[j] = doc.ID
		}

		// 转换为float32
		vec := make([]float32, len(embeddings[j]))
		for k, v := range embeddings[j] {
			vec[k] = float32(v)
		}
		vectors[j] = vec
		contents[j] = doc.Content

		// 序列化metadata
		metadataBytes, err := json.Marshal(doc.MetaData)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal metadata: %w", err)
		}
		metadatas[j] = metadataBytes
	}

	// 3. 插入数据
	columns := []entity.Column{
		entity.NewColumnVarChar("id", ids),
		entity.NewColumnFloatVector("vector", 2048, vectors),
		entity.NewColumnVarChar("content", contents),
		entity.NewColumnJSONBytes("metadata", metadatas),
	}

	// 3. 插入数据
	log.Printf("[DirectMilvusIndexer] 准备插入 %d 条数据", len(docs))
	_, err = i.cli.(interface {
		Insert(ctx context.Context, collectionName string, partitionName string, columns ...entity.Column) (entity.Column, error)
	}).Insert(ctx, common.MilvusCollectionName, "", columns...)
	if err != nil {
		return nil, fmt.Errorf("failed to insert: %w", err)
	}
	log.Printf("[DirectMilvusIndexer] 插入成功")

	// 注意：不调用Flush，Milvus会自动在后台flush
	// 如果需要立即flush，可以使用异步方式

	return ids, nil
}

// GetType 返回类型
func (i *DirectMilvusIndexer) GetType() string {
	return "DirectMilvusIndexer"
}

// IsOptional 返回是否可选
func (i *DirectMilvusIndexer) IsOptional() bool {
	return false
}

// NewMilvusIndexer 创建Milvus索引器（兼容eino-ext接口）
func NewMilvusIndexer(ctx context.Context) (indexer.Indexer, error) {
	return NewDirectMilvusIndexer(ctx)
}
