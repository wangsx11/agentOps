package client

import (
	"SuperBizAgent/utility/common"
	"context"
	"fmt"
	"log"

	cli "github.com/milvus-io/milvus-sdk-go/v2/client"
	"github.com/milvus-io/milvus-sdk-go/v2/entity"
)

func NewMilvusClient(ctx context.Context) (cli.Client, error) {
	return NewMilvusClientWithRecreate(ctx, true)
}

func NewMilvusClientWithRecreate(ctx context.Context, recreate bool) (cli.Client, error) {
	// 1. 先连接default数据库
	defaultClient, err := cli.NewClient(ctx, cli.Config{
		Address: "localhost:19530",
		DBName:  "default",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to default database: %w", err)
	}
	// 2. 检查agent数据库���否存在，不存在则创建
	databases, err := defaultClient.ListDatabases(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list databases: %w", err)
	}
	agentDBExists := false
	for _, db := range databases {
		if db.Name == common.MilvusDBName {
			agentDBExists = true
			break
		}
	}
	if !agentDBExists {
		err = defaultClient.CreateDatabase(ctx, common.MilvusDBName)
		if err != nil {
			return nil, fmt.Errorf("failed to create agent database: %w", err)
		}
	}

	// 3. 创建连接到agent数据库的客户端
	agentClient, err := cli.NewClient(ctx, cli.Config{
		Address: "localhost:19530",
		DBName:  common.MilvusDBName,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to agent database: %w", err)
	}
	// 4. 检查biz collection是否存在，存在则删除并重新创建（仅在recreate=true时）
	collections, err := agentClient.ListCollections(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list collections: %w", err)
	}

	collectionExists := false
	for _, collection := range collections {
		if collection.Name == common.MilvusCollectionName {
			collectionExists = true
			if recreate {
				log.Printf("Found existing collection %s, dropping it...", common.MilvusCollectionName)
				// 删除旧collection
				err = agentClient.DropCollection(ctx, common.MilvusCollectionName)
				if err != nil {
					log.Printf("Warning: failed to drop collection: %v", err)
				}
			} else {
				log.Printf("Collection %s already exists, reusing it", common.MilvusCollectionName)
			}
			break
		}
	}

	// 如果collection不存在或被删除了，则创建新的
	if !collectionExists || recreate {
		// 创建新的biz collection的schema
		schema := &entity.Schema{
			CollectionName: common.MilvusCollectionName,
			Description:    "Business knowledge collection",
			Fields:         fields,
		}

		err = agentClient.CreateCollection(ctx, schema, entity.DefaultShardNumber)
		if err != nil {
			return nil, fmt.Errorf("failed to create biz collection: %w", err)
		}

		// 为vector字段创建索引（FloatVector使用L2距离）
		vectorIndex, err := entity.NewIndexAUTOINDEX(entity.L2)
		if err != nil {
			return nil, fmt.Errorf("failed to create vector index: %w", err)
		}
		err = agentClient.CreateIndex(ctx, common.MilvusCollectionName, "vector", vectorIndex, false)
		if err != nil {
			return nil, fmt.Errorf("failed to create vector index: %w", err)
		}

		// 加载collection到内存
		err = agentClient.LoadCollection(ctx, common.MilvusCollectionName, false)
		if err != nil {
			return nil, fmt.Errorf("failed to load biz collection: %w", err)
		}

		log.Printf("Successfully created and loaded collection: %s", common.MilvusCollectionName)
	} else {
		// 如果复用已存在的collection，确保它已加载
		err = agentClient.LoadCollection(ctx, common.MilvusCollectionName, false)
		if err != nil {
			return nil, fmt.Errorf("failed to load biz collection: %w", err)
		}
		log.Printf("Successfully loaded existing collection: %s", common.MilvusCollectionName)
	}

	// 关闭default数据库连接
	defaultClient.Close()

	return agentClient, nil
}

var fields = []*entity.Field{
	{
		Name:     "id",
		DataType: entity.FieldTypeVarChar,
		TypeParams: map[string]string{
			"max_length": "256",
		},
		PrimaryKey: true,
	},
	{
		Name:     "vector",
		DataType: entity.FieldTypeFloatVector,
		TypeParams: map[string]string{
			"dim": "2048", // 火山引擎 doubao-embedding-vision-250615 的向量维度
		},
	},
	{
		Name:     "content",
		DataType: entity.FieldTypeVarChar,
		TypeParams: map[string]string{
			"max_length": "8192",
		},
	},
	{
		Name:     "metadata",
		DataType: entity.FieldTypeJSON,
	},
}
