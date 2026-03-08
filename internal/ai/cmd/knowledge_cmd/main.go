package main

import (
	"context"
	"fmt"
	"log"

	"SuperBizAgent/internal/ai/agent/knowledge_index_pipeline"

	"github.com/cloudwego/eino/components/document"
	"github.com/cloudwego/eino/compose"
	"SuperBizAgent/utility/log_call_back"
)

func main() {
	ctx := context.Background()

	// 构建pipeline
	log.Println("构建knowledge indexing pipeline...")
	r, err := knowledge_index_pipeline.BuildKnowledgeIndexing(ctx)
	if err != nil {
		log.Fatalf("构建pipeline失败: %v", err)
	}

	// 索引文件
	filePath := "/home/wsx/go_project/oncall/SuperBizAgent-release-2026-01-09/internal/ai/cmd/knowledge_cmd/docs/Go 内存管理详解.md"
	log.Printf("开始索引文件: %s", filePath)

	ids, err := r.Invoke(ctx, document.Source{URI: filePath}, compose.WithCallbacks(log_call_back.LogCallback(nil)))
	if err != nil {
		log.Fatalf("索引失败: %v", err)
	}

	log.Printf("✅ 索引成功! 共 %d 个文档块", len(ids))
	fmt.Println("IDs:", ids)
}
