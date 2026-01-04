package dto

// Response 通用响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// Success 成功响应
func Success(data interface{}) *Response {
	return &Response{
		Code:    0,
		Message: "success",
		Data:    data,
	}
}

// Error 错误响应
func Error(code int, message string) *Response {
	return &Response{
		Code:    code,
		Message: message,
		Data:    nil,
	}
}

// PageResponse 分页响应
type PageResponse struct {
	Total int64       `json:"total"`
	List  interface{} `json:"list"`
}

// NewPageResponse 创建分页响应
func NewPageResponse(total int64, list interface{}) *PageResponse {
	return &PageResponse{
		Total: total,
		List:  list,
	}
}
