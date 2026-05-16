package main

// MCPContent MCP 内容
type MCPContent struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
	Data     string `json:"data,omitempty"`
}

// MCPToolResult MCP 工具结果
type MCPToolResult struct {
	Content []MCPContent `json:"content"`
	IsError bool         `json:"isError,omitempty"`
}

// LoginStatusResponse 登录状态响应
type LoginStatusResponse struct {
	IsLoggedIn bool   `json:"is_logged_in"`
	Username   string `json:"username,omitempty"`
}

// LoginQrcodeResponse 登录二维码响应
type LoginQrcodeResponse struct {
	Timeout    string `json:"timeout"`
	IsLoggedIn bool   `json:"is_logged_in"`
	Img        string `json:"img,omitempty"`
}

// GroupsListResponse 星球列表响应
type GroupsListResponse struct {
	Groups []Group `json:"groups"`
	Count  int     `json:"count"`
}

// Group 星球信息
type Group struct {
	GroupID     string `json:"group_id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	MemberCount int    `json:"member_count,omitempty"`
	TopicCount  int    `json:"topic_count,omitempty"`
	Avatar      string `json:"avatar,omitempty"`
}

// TopicsListResponse 主题列表响应
type TopicsListResponse struct {
	Topics []Topic `json:"topics"`
	Count  int     `json:"count"`
}

// Topic 主题/帖子信息
type Topic struct {
	TopicID      string   `json:"topic_id"`
	GroupID      string   `json:"group_id"`
	Type         string   `json:"type"` // talk/question/task
	Title        string   `json:"title,omitempty"`
	Content      string   `json:"content"`
	Images       []string `json:"images,omitempty"`
	Author       Author   `json:"author"`
	CreateTime   string   `json:"create_time"`
	LikeCount    int      `json:"like_count"`
	CommentCount int      `json:"comment_count"`
	RewardCount  int      `json:"reward_count,omitempty"`
	Digested     bool     `json:"digested"` // 是否加精
}

// Author 作者信息
type Author struct {
	UserID  string `json:"user_id"`
	Name    string `json:"name"`
	Avatar  string `json:"avatar,omitempty"`
	IsOwner bool   `json:"is_owner,omitempty"`
	IsAdmin bool   `json:"is_admin,omitempty"`
}

// TopicDetailResponse 主题详情响应
type TopicDetailResponse struct {
	Topic         Topic     `json:"topic"`
	Comments      []Comment `json:"comments"`
	AnswerContent string    `json:"answer_content,omitempty"` // Q&A topic answer body
	AnswerAuthor  Author    `json:"answer_author,omitempty"`  // Q&A topic answer author
}

// Comment 评论
type Comment struct {
	CommentID  string  `json:"comment_id"`
	Content    string  `json:"content"`
	Author     Author  `json:"author"`
	CreateTime string  `json:"create_time"`
	LikeCount  int     `json:"like_count"`
	ReplyTo    *Author `json:"reply_to,omitempty"`
}

// PublishRequest 发布请求
type PublishRequest struct {
	GroupID string   `json:"group_id" binding:"required"`
	Type    string   `json:"type"` // talk/question
	Content string   `json:"content" binding:"required"`
	Images  []string `json:"images,omitempty"`
}

// PublishResponse 发布响应
type PublishResponse struct {
	TopicID string `json:"topic_id,omitempty"`
	Status  string `json:"status"`
}

// CommentRequest 评论请求
type CommentRequest struct {
	TopicID string `json:"topic_id" binding:"required"`
	Content string `json:"content" binding:"required"`
}

// CommentResponse 评论响应
type CommentResponse struct {
	CommentID string `json:"comment_id,omitempty"`
	Success   bool   `json:"success"`
	Message   string `json:"message"`
}

// ActionResult 通用操作结果
type ActionResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
