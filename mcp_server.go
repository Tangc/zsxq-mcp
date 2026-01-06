package main

import (
	"context"
	"fmt"
	"runtime/debug"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sirupsen/logrus"
)

// Helper functions for annotation pointers
func boolPtr(b bool) *bool { return &b }

// MCP 工具参数结构体定义

// ListTopicsArgs 获取主题列表的参数
type ListTopicsArgs struct {
	GroupID string `json:"group_id" jsonschema:"星球ID"`
}

// GetTopicDetailArgs 获取主题详情的参数
type GetTopicDetailArgs struct {
	TopicID string `json:"topic_id" jsonschema:"主题ID"`
}

// SearchTopicsArgs 搜索主题的参数
type SearchTopicsArgs struct {
	GroupID string `json:"group_id" jsonschema:"星球ID"`
	Keyword string `json:"keyword" jsonschema:"搜索关键词"`
}

// PublishContentArgs 发布内容的参数
type PublishContentArgs struct {
	GroupID string   `json:"group_id" jsonschema:"星球ID"`
	Type    string   `json:"type,omitempty" jsonschema:"内容类型（talk/question），默认为talk"`
	Content string   `json:"content" jsonschema:"发布内容"`
	Images  []string `json:"images,omitempty" jsonschema:"图片路径列表（可选）"`
}

// PostCommentArgs 发表评论的参数
type PostCommentArgs struct {
	TopicID string `json:"topic_id" jsonschema:"主题ID"`
	Content string `json:"content" jsonschema:"评论内容"`
}

// LikeTopicArgs 点赞的参数
type LikeTopicArgs struct {
	TopicID string `json:"topic_id" jsonschema:"主题ID"`
}

// InitMCPServer 初始化 MCP Server
func InitMCPServer(appServer *AppServer) *mcp.Server {
	// 创建 MCP Server
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "zsxq-mcp",
			Version: "1.0.0",
		},
		nil,
	)

	// 注册所有工具
	registerTools(server, appServer)

	logrus.Info("MCP Server initialized with official SDK")

	return server
}

func withPanicRecovery[T any](
	toolName string,
	handler func(context.Context, *mcp.CallToolRequest, T) (*mcp.CallToolResult, any, error),
) func(context.Context, *mcp.CallToolRequest, T) (*mcp.CallToolResult, any, error) {

	return func(ctx context.Context, req *mcp.CallToolRequest, args T) (result *mcp.CallToolResult, resp any, err error) {
		defer func() {
			if r := recover(); r != nil {
				logrus.WithFields(logrus.Fields{
					"tool":  toolName,
					"panic": r,
				}).Error("Tool handler panicked")

				logrus.Errorf("Stack trace:\n%s", debug.Stack())

				result = &mcp.CallToolResult{
					Content: []mcp.Content{
						&mcp.TextContent{
							Text: fmt.Sprintf("工具 %s 执行时发生内部错误: %v\n\n请查看服务端日志获取详细信息。", toolName, r),
						},
					},
					IsError: true,
				}
				resp = nil
				err = nil
			}
		}()

		return handler(ctx, req, args)
	}
}

// registerTools 注册所有 MCP 工具
func registerTools(server *mcp.Server, appServer *AppServer) {
	// 工具 1: 检查登录状态
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "check_login_status",
			Description: "检查知识星球登录状态",
			Annotations: &mcp.ToolAnnotations{
				Title:        "Check Login Status",
				ReadOnlyHint: true,
			},
		},
		withPanicRecovery("check_login_status", func(ctx context.Context, req *mcp.CallToolRequest, _ any) (*mcp.CallToolResult, any, error) {
			result := appServer.handleCheckLoginStatus(ctx)
			return convertToMCPResult(result), nil, nil
		}),
	)

	// 工具 2: 获取登录二维码
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "get_login_qrcode",
			Description: "获取知识星球登录二维码（返回 Base64 图片和超时时间）",
			Annotations: &mcp.ToolAnnotations{
				Title:        "Get Login QR Code",
				ReadOnlyHint: true,
			},
		},
		withPanicRecovery("get_login_qrcode", func(ctx context.Context, req *mcp.CallToolRequest, _ any) (*mcp.CallToolResult, any, error) {
			result := appServer.handleGetLoginQrcode(ctx)
			return convertToMCPResult(result), nil, nil
		}),
	)

	// 工具 3: 删除 cookies（登录重置）
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "delete_cookies",
			Description: "删除 cookies 文件，重置登录状态。删除后需要重新登录。",
			Annotations: &mcp.ToolAnnotations{
				Title:           "Delete Cookies",
				DestructiveHint: boolPtr(true),
			},
		},
		withPanicRecovery("delete_cookies", func(ctx context.Context, req *mcp.CallToolRequest, _ any) (*mcp.CallToolResult, any, error) {
			result := appServer.handleDeleteCookies(ctx)
			return convertToMCPResult(result), nil, nil
		}),
	)

	// 工具 4: 获取星球列表
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "list_groups",
			Description: "获取我加入的知识星球列表",
			Annotations: &mcp.ToolAnnotations{
				Title:        "List Groups",
				ReadOnlyHint: true,
			},
		},
		withPanicRecovery("list_groups", func(ctx context.Context, req *mcp.CallToolRequest, _ any) (*mcp.CallToolResult, any, error) {
			result := appServer.handleListGroups(ctx)
			return convertToMCPResult(result), nil, nil
		}),
	)

	// 工具 5: 获取主题列表
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "list_topics",
			Description: "获取指定星球内的主题列表",
			Annotations: &mcp.ToolAnnotations{
				Title:        "List Topics",
				ReadOnlyHint: true,
			},
		},
		withPanicRecovery("list_topics", func(ctx context.Context, req *mcp.CallToolRequest, args ListTopicsArgs) (*mcp.CallToolResult, any, error) {
			result := appServer.handleListTopics(ctx, args.GroupID)
			return convertToMCPResult(result), nil, nil
		}),
	)

	// 工具 6: 获取主题详情
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "get_topic_detail",
			Description: "获取知识星球主题详情，包括内容、作者信息和评论列表",
			Annotations: &mcp.ToolAnnotations{
				Title:        "Get Topic Detail",
				ReadOnlyHint: true,
			},
		},
		withPanicRecovery("get_topic_detail", func(ctx context.Context, req *mcp.CallToolRequest, args GetTopicDetailArgs) (*mcp.CallToolResult, any, error) {
			result := appServer.handleGetTopicDetail(ctx, args.TopicID)
			return convertToMCPResult(result), nil, nil
		}),
	)

	// 工具 7: 搜索主题
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "search_topics",
			Description: "在指定星球内搜索主题",
			Annotations: &mcp.ToolAnnotations{
				Title:        "Search Topics",
				ReadOnlyHint: true,
			},
		},
		withPanicRecovery("search_topics", func(ctx context.Context, req *mcp.CallToolRequest, args SearchTopicsArgs) (*mcp.CallToolResult, any, error) {
			result := appServer.handleSearchTopics(ctx, args.GroupID, args.Keyword)
			return convertToMCPResult(result), nil, nil
		}),
	)

	// 工具 8: 发布内容
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "publish_content",
			Description: "发布内容到知识星球",
			Annotations: &mcp.ToolAnnotations{
				Title:           "Publish Content",
				DestructiveHint: boolPtr(true),
			},
		},
		withPanicRecovery("publish_content", func(ctx context.Context, req *mcp.CallToolRequest, args PublishContentArgs) (*mcp.CallToolResult, any, error) {
			result := appServer.handlePublishContent(ctx, args)
			return convertToMCPResult(result), nil, nil
		}),
	)

	// 工具 9: 发表评论
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "post_comment",
			Description: "发表评论到知识星球主题",
			Annotations: &mcp.ToolAnnotations{
				Title:           "Post Comment",
				DestructiveHint: boolPtr(true),
			},
		},
		withPanicRecovery("post_comment", func(ctx context.Context, req *mcp.CallToolRequest, args PostCommentArgs) (*mcp.CallToolResult, any, error) {
			result := appServer.handlePostComment(ctx, args.TopicID, args.Content)
			return convertToMCPResult(result), nil, nil
		}),
	)

	// 工具 10: 点赞主题
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "like_topic",
			Description: "点赞知识星球主题",
			Annotations: &mcp.ToolAnnotations{
				Title:           "Like Topic",
				DestructiveHint: boolPtr(true),
			},
		},
		withPanicRecovery("like_topic", func(ctx context.Context, req *mcp.CallToolRequest, args LikeTopicArgs) (*mcp.CallToolResult, any, error) {
			result := appServer.handleLikeTopic(ctx, args.TopicID)
			return convertToMCPResult(result), nil, nil
		}),
	)

	logrus.Infof("Registered %d MCP tools", 10)
}

// convertToMCPResult 将自定义的 MCPToolResult 转换为官方 SDK 的格式
func convertToMCPResult(result *MCPToolResult) *mcp.CallToolResult {
	var contents []mcp.Content
	for _, c := range result.Content {
		switch c.Type {
		case "text":
			contents = append(contents, &mcp.TextContent{Text: c.Text})
		case "image":
			// 解码 base64 字符串为 []byte
			contents = append(contents, &mcp.TextContent{
				Text: fmt.Sprintf("[图片: %s]", c.MimeType),
			})
		}
	}

	return &mcp.CallToolResult{
		Content: contents,
		IsError: result.IsError,
	}
}
