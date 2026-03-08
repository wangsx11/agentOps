package gin_api

// ChatReq 对话请求
type ChatReq struct {
	ID       string `json:"id" binding:"required"`
	Question string `json:"question" binding:"required"`
}

// ChatRes 对话响应
type ChatRes struct {
	Answer string `json:"answer"`
}

// ChatStreamReq 流式对话请求
type ChatStreamReq struct {
	ID       string `json:"id" binding:"required"`
	Question string `json:"question" binding:"required"`
}

// FileUploadRes 文件上传响应
type FileUploadRes struct {
	FileName string `json:"fileName"`
	FilePath string `json:"filePath"`
	FileSize int64  `json:"fileSize"`
}

// AIOpsRes AI运维响应
type AIOpsRes struct {
	Result string   `json:"result"`
	Detail []string `json:"detail"`
}
