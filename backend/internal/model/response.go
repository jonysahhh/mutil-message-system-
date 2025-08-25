package model

import "time"

// Response 统一响应结构
type Response struct {
	Success   bool        `json:"success"`
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
	RequestID string      `json:"request_id,omitempty"`
}

// PageResponse 分页响应结构
type PageResponse struct {
	List       interface{} `json:"list"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	Size       int         `json:"size"`
	TotalPages int         `json:"total_pages"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      UserInfo  `json:"user"`
}

// UserInfo 用户信息
type UserInfo struct {
	ID       uint     `json:"id"`
	Username string   `json:"username"`
	Email    string   `json:"email"`
	FullName string   `json:"full_name"`
	Avatar   string   `json:"avatar"`
	Status   Status   `json:"status"`
	Roles    []string `json:"roles"`
}

// ErrorResponse 错误响应
type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// SuccessResponse 成功响应
func SuccessResponse(data interface{}) *Response {
	return &Response{
		Success:   true,
		Code:      200,
		Message:   "Success",
		Data:      data,
		Timestamp: time.Now(),
	}
}

// ErrorResponseWithCode 带状态码的错误响应
func ErrorResponseWithCode(code int, message string) *Response {
	return &Response{
		Success:   false,
		Code:      code,
		Message:   message,
		Timestamp: time.Now(),
	}
}

// PagedResponse 分页响应
func PagedResponse(list interface{}, total int64, page, size int) *Response {
	totalPages := int(total) / size
	if int(total)%size > 0 {
		totalPages++
	}

	return &Response{
		Success: true,
		Code:    200,
		Message: "Success",
		Data: PageResponse{
			List:       list,
			Total:      total,
			Page:       page,
			Size:       size,
			TotalPages: totalPages,
		},
		Timestamp: time.Now(),
	}
}
