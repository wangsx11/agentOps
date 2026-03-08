package handlers

import (
	"SuperBizAgent/gin_api"
	"SuperBizAgent/internal/ai/agent/chat_pipeline"
		loader2 "SuperBizAgent/internal/ai/loader"
	plan_execute_replan "SuperBizAgent/internal/ai/agent/plan_execute_replan"
	"SuperBizAgent/utility/client"
	"SuperBizAgent/utility/common"
	"SuperBizAgent/utility/log_call_back"
	"SuperBizAgent/utility/mem"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudwego/eino/components/document"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	"sync"
	"github.com/gin-gonic/gin"
)

// ChatHandler 处理对话请求
func ChatHandler(c *gin.Context) {
	var req gin_api.ChatReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	userMessage := &chat_pipeline.UserMessage{
		ID:      req.ID,
		Query:   req.Question,
		History: mem.GetSimpleMemory(req.ID).GetMessages(),
	}

	runner, err := chat_pipeline.BuildChatAgent(ctx)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	out, err := runner.Invoke(ctx, userMessage, compose.WithCallbacks(log_call_back.LogCallback(nil)))
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	// 保存对话历史
	mem.GetSimpleMemory(req.ID).SetMessages(schema.UserMessage(req.Question))
	mem.GetSimpleMemory(req.ID).SetMessages(schema.SystemMessage(out.Content))

	c.Set("response_data", gin_api.ChatRes{
		Answer: out.Content,
	})
}

// ChatStreamHandler 处理流式对话请求
func ChatStreamHandler(c *gin.Context) {
	var req gin_api.ChatStreamReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	ctx = context.WithValue(ctx, "client_id", req.ID)

	userMessage := &chat_pipeline.UserMessage{
		ID:      req.ID,
		Query:   req.Question,
		History: mem.GetSimpleMemory(req.ID).GetMessages(),
	}

	runner, err := chat_pipeline.BuildChatAgent(ctx)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	sr, err := runner.Stream(ctx, userMessage, compose.WithCallbacks(log_call_back.LogCallback(nil)))
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer sr.Close()

	// 设置SSE响应头
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Transfer-Encoding", "chunked")

	var fullResponse strings.Builder
	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		c.JSON(500, gin.H{"error": "streaming not supported"})
		return
	}

	defer func() {
		completeResponse := fullResponse.String()
		if completeResponse != "" {
			mem.GetSimpleMemory(req.ID).SetMessages(schema.UserMessage(req.Question))
			mem.GetSimpleMemory(req.ID).SetMessages(schema.SystemMessage(completeResponse))
		}
	}()

	for {
		chunk, err := sr.Recv()
		if errors.Is(err, io.EOF) {
			fmt.Fprintf(c.Writer, "event: done\ndata: Stream completed\n\n")
			flusher.Flush()
			return
		}
		if err != nil {
			fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", err.Error())
			flusher.Flush()
			return
		}
		fullResponse.WriteString(chunk.Content)
		fmt.Fprintf(c.Writer, "event: message\ndata: %s\n\n", chunk.Content)
		flusher.Flush()
	}
}

// FileUploadHandler 处理文件上传请求
func FileUploadHandler(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(400, gin.H{"error": "请上传文件"})
		return
	}

	// 确保保存目录存在
	if _, err := os.Stat(common.FileDir); os.IsNotExist(err) {
		if err := os.MkdirAll(common.FileDir, 0755); err != nil {
			c.JSON(500, gin.H{"error": fmt.Sprintf("创建目录失败: %s", common.FileDir)})
			return
		}
	}

	// 保存文件
	filePath := filepath.Join(common.FileDir, file.Filename)
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("保存文件失败: %v", err)})
		return
	}

	// 获取文件信息
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("获取文件信息失败: %v", err)})
		return
	}

	// 构建知识库索引
	if err := buildIntoIndex(c.Request.Context(), filePath); err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("构建知识库失败: %v", err)})
		return
	}

	c.Set("response_data", gin_api.FileUploadRes{
		FileName: file.Filename,
		FilePath: filePath,
		FileSize: fileInfo.Size(),
	})
}

// AIOpsHandler 处理AI运维请求
func AIOpsHandler(c *gin.Context) {
	query := `
"1. 你是一个智能的服务告警分析助手,首先调用工具query_prometheus_alerts获取所有活跃的告警。"
"2. 分别根据告警的名称调用工具query_internal_docs，获取告警名对应的处理方案。"
"3. 完全遵循内部文档的内容进行查询和分析,不允许使用文档外的任何信息。"
"4. 涉及到时间的参数都需要先通过工具get_current_time获取当前时间,再结合工具的时间要求进行传参。"
"5. 涉及到日志的查询,需要先通过日志工具获取相关日志信息，参数必须携带地域和日志主题。"
"6. 分别将告警对应查询到的信息进行总结分析,最后生成告警运维分析报告，格式如下：
告警分析报告
---
# 告警处理详情
## 活跃告警清单
## 告警根因分析N(第N个告警)
## 处理方案执行N(第N个告警)
## 结论
`

	resp, detail, err := plan_execute_replan.BuildPlanAgent(c.Request.Context(), query)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	if resp == "" {
		c.JSON(500, gin.H{"error": "内部错误"})
		return
	}

	c.Set("response_data", gin_api.AIOpsRes{
		Result: resp,
		Detail: detail,
	})
}

func buildIntoIndex(ctx context.Context, path string) error {
	r, err := getKnowledgeIndexPipeline(ctx)
	if err != nil {
		return fmt.Errorf("build knowledge indexing failed: %w", err)
	}

	// 创建文件加载器
	loader, err := loader2.NewFileLoader(ctx)
	if err != nil {
		return fmt.Errorf("new file loader failed: %w", err)
	}

	// 加载文档
	docs, err := loader.Load(ctx, document.Source{URI: path})
	if err != nil {
		return fmt.Errorf("load document failed: %w", err)
	}

	// 连接Milvus
	cli, err := client.NewMilvusClient(ctx)
	if err != nil {
		return fmt.Errorf("connect milvus failed: %w", err)
	}

	// 删除旧的相同来源数据
	expr := fmt.Sprintf(`metadata["_source"] == "%s"`, docs[0].MetaData["_source"])
	queryResult, err := cli.Query(ctx, common.MilvusCollectionName, []string{}, expr, []string{"id"})
	if err == nil && len(queryResult) > 0 {
		// 提取需要删除的ID
		var idsToDelete []string
		for _, column := range queryResult {
			if column.Name() == "id" {
				for i := 0; i < column.Len(); i++ {
					if id, err := column.GetAsString(i); err == nil {
						idsToDelete = append(idsToDelete, id)
					}
				}
			}
		}

		// 删除旧数据
		if len(idsToDelete) > 0 {
			deleteExpr := fmt.Sprintf(`id in ["%s"]`, strings.Join(idsToDelete, `","`))
			err = cli.Delete(ctx, common.MilvusCollectionName, "", deleteExpr)
			if err != nil {
				fmt.Printf("[warn] delete existing data failed: %v\n", err)
			} else {
				fmt.Printf("[info] deleted %d existing records with _source: %s\n", len(idsToDelete), docs[0].MetaData["_source"])
			}
		}
	}

	// 执行索引
	ids, err := r.Invoke(ctx, document.Source{URI: path}, compose.WithCallbacks(log_call_back.LogCallback(nil)))
	if err != nil {
		return fmt.Errorf("invoke index graph failed: %w", err)
	}

	fmt.Printf("[done] indexing file: %s, len of parts: %d\n", path, len(ids))
	return nil
}
// ==================== 缓存优化 ====================
var (
	knowledgeIndexCache compose.Runnable[document.Source, []string]
	knowledgeIndexMutex sync.RWMutex
)

func getKnowledgeIndexPipeline(ctx context.Context) (compose.Runnable[document.Source, []string], error) {
	knowledgeIndexMutex.RLock()
	if knowledgeIndexCache != nil {
		knowledgeIndexMutex.RUnlock()
		return knowledgeIndexCache, nil
	}
	knowledgeIndexMutex.RUnlock()

	knowledgeIndexMutex.Lock()
	defer knowledgeIndexMutex.Unlock()

	if knowledgeIndexCache != nil {
		return knowledgeIndexCache, nil
	}

	r, err := getKnowledgeIndexPipeline(ctx)
	if err != nil {
		return nil, fmt.Errorf("build knowledge indexing failed: %w", err)
	}

	knowledgeIndexCache = r
	return r, nil
}

func GetWarmupPipeline(ctx context.Context) (interface{}, error) {
	return getKnowledgeIndexPipeline(ctx)
}
