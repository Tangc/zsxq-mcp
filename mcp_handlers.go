package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/Tangc/zsxq-mcp/cookies"
)

// MCP 工具处理函数

// handleCheckLoginStatus 处理检查登录状态
func (s *AppServer) handleCheckLoginStatus(ctx context.Context) *MCPToolResult {
	logrus.Info("MCP: 检查登录状态")

	status, err := s.zsxqService.CheckLoginStatus(ctx)
	if err != nil {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: "检查登录状态失败: " + err.Error(),
			}},
			IsError: true,
		}
	}

	var resultText string
	if status.IsLoggedIn {
		resultText = fmt.Sprintf("✅ 已登录\n用户名: %s\n\n你可以使用其他功能了。", status.Username)
	} else {
		resultText = "❌ 未登录\n\n请使用 get_login_qrcode 工具获取二维码进行登录。"
	}

	return &MCPToolResult{
		Content: []MCPContent{{
			Type: "text",
			Text: resultText,
		}},
	}
}

// handleGetLoginQrcode 处理获取登录二维码请求
func (s *AppServer) handleGetLoginQrcode(ctx context.Context) *MCPToolResult {
	logrus.Info("MCP: 获取登录扫码图片")

	result, err := s.zsxqService.GetLoginQrcode(ctx)
	if err != nil {
		return &MCPToolResult{
			Content: []MCPContent{{Type: "text", Text: "获取登录扫码图片失败: " + err.Error()}},
			IsError: true,
		}
	}

	if result.IsLoggedIn {
		return &MCPToolResult{
			Content: []MCPContent{{Type: "text", Text: "你当前已处于登录状态"}},
		}
	}

	now := time.Now()
	deadline := now.Add(4 * time.Minute).Format("2006-01-02 15:04:05")

	// 保存二维码到文件
	qrcodePath := ""
	imgData := strings.TrimPrefix(result.Img, "data:image/png;base64,")
	if decoded, err := base64.StdEncoding.DecodeString(imgData); err == nil {
		// 保存到当前工作目录
		cwd, _ := os.Getwd()
		qrcodePath = filepath.Join(cwd, "qrcode_login.png")
		if err := os.WriteFile(qrcodePath, decoded, 0644); err != nil {
			logrus.Warnf("保存二维码文件失败: %v", err)
			qrcodePath = ""
		} else {
			logrus.Infof("二维码已保存到: %s", qrcodePath)
		}
	}

	textContent := "请用微信在 " + deadline + " 前扫码登录知识星球 👇"
	if qrcodePath != "" {
		textContent += "\n\n📁 二维码已保存到: " + qrcodePath
	}

	contents := []MCPContent{
		{Type: "text", Text: textContent},
		{
			Type:     "image",
			MimeType: "image/png",
			Data:     imgData,
		},
	}
	return &MCPToolResult{Content: contents}
}

// handleDeleteCookies 处理删除 cookies 请求
func (s *AppServer) handleDeleteCookies(ctx context.Context) *MCPToolResult {
	logrus.Info("MCP: 删除 cookies，重置登录状态")

	err := s.zsxqService.DeleteCookies(ctx)
	if err != nil {
		return &MCPToolResult{
			Content: []MCPContent{{Type: "text", Text: "删除 cookies 失败: " + err.Error()}},
			IsError: true,
		}
	}

	cookiePath := cookies.GetCookiesFilePath()
	resultText := fmt.Sprintf("Cookies 已成功删除，登录状态已重置。\n\n删除的文件路径: %s\n\n下次操作时，需要重新登录。", cookiePath)
	return &MCPToolResult{
		Content: []MCPContent{{
			Type: "text",
			Text: resultText,
		}},
	}
}

// handleListGroups 处理获取星球列表
func (s *AppServer) handleListGroups(ctx context.Context) *MCPToolResult {
	logrus.Info("MCP: 获取星球列表")

	result, err := s.zsxqService.ListGroups(ctx)
	if err != nil {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: "获取星球列表失败: " + err.Error(),
			}},
			IsError: true,
		}
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: fmt.Sprintf("获取星球列表成功，但序列化失败: %v", err),
			}},
			IsError: true,
		}
	}

	return &MCPToolResult{
		Content: []MCPContent{{
			Type: "text",
			Text: string(jsonData),
		}},
	}
}

// handleListTopics 处理获取主题列表
func (s *AppServer) handleListTopics(ctx context.Context, groupID string) *MCPToolResult {
	logrus.Infof("MCP: 获取主题列表 - 星球ID: %s", groupID)

	if groupID == "" {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: "获取主题列表失败: 缺少group_id参数",
			}},
			IsError: true,
		}
	}

	result, err := s.zsxqService.ListTopics(ctx, groupID)
	if err != nil {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: "获取主题列表失败: " + err.Error(),
			}},
			IsError: true,
		}
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: fmt.Sprintf("获取主题列表成功，但序列化失败: %v", err),
			}},
			IsError: true,
		}
	}

	return &MCPToolResult{
		Content: []MCPContent{{
			Type: "text",
			Text: string(jsonData),
		}},
	}
}

// handleGetTopicDetail 处理获取主题详情
func (s *AppServer) handleGetTopicDetail(ctx context.Context, topicID string) *MCPToolResult {
	logrus.Infof("MCP: 获取主题详情 - 主题ID: %s", topicID)

	if topicID == "" {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: "获取主题详情失败: 缺少topic_id参数",
			}},
			IsError: true,
		}
	}

	result, err := s.zsxqService.GetTopicDetail(ctx, topicID)
	if err != nil {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: "获取主题详情失败: " + err.Error(),
			}},
			IsError: true,
		}
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: fmt.Sprintf("获取主题详情成功，但序列化失败: %v", err),
			}},
			IsError: true,
		}
	}

	return &MCPToolResult{
		Content: []MCPContent{{
			Type: "text",
			Text: string(jsonData),
		}},
	}
}

// handleSearchTopics 处理搜索主题
func (s *AppServer) handleSearchTopics(ctx context.Context, groupID, keyword string) *MCPToolResult {
	logrus.Infof("MCP: 搜索主题 - 星球ID: %s, 关键词: %s", groupID, keyword)

	if groupID == "" {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: "搜索主题失败: 缺少group_id参数",
			}},
			IsError: true,
		}
	}

	if keyword == "" {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: "搜索主题失败: 缺少keyword参数",
			}},
			IsError: true,
		}
	}

	result, err := s.zsxqService.SearchTopics(ctx, groupID, keyword)
	if err != nil {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: "搜索主题失败: " + err.Error(),
			}},
			IsError: true,
		}
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: fmt.Sprintf("搜索主题成功，但序列化失败: %v", err),
			}},
			IsError: true,
		}
	}

	return &MCPToolResult{
		Content: []MCPContent{{
			Type: "text",
			Text: string(jsonData),
		}},
	}
}

// handlePublishContent 处理发布内容
func (s *AppServer) handlePublishContent(ctx context.Context, args PublishContentArgs) *MCPToolResult {
	logrus.Infof("MCP: 发布内容 - 星球ID: %s", args.GroupID)

	if args.GroupID == "" {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: "发布内容失败: 缺少group_id参数",
			}},
			IsError: true,
		}
	}

	if args.Content == "" {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: "发布内容失败: 缺少content参数",
			}},
			IsError: true,
		}
	}

	req := &PublishRequest{
		GroupID: args.GroupID,
		Type:    args.Type,
		Content: args.Content,
		Images:  args.Images,
	}

	result, err := s.zsxqService.PublishContent(ctx, req)
	if err != nil {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: "发布内容失败: " + err.Error(),
			}},
			IsError: true,
		}
	}

	return &MCPToolResult{
		Content: []MCPContent{{
			Type: "text",
			Text: fmt.Sprintf("✅ 内容发布成功\n状态: %s", result.Status),
		}},
	}
}

// handlePostComment 处理发表评论
func (s *AppServer) handlePostComment(ctx context.Context, topicID, content string) *MCPToolResult {
	logrus.Infof("MCP: 发表评论 - 主题ID: %s", topicID)

	if topicID == "" {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: "发表评论失败: 缺少topic_id参数",
			}},
			IsError: true,
		}
	}

	if content == "" {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: "发表评论失败: 缺少content参数",
			}},
			IsError: true,
		}
	}

	result, err := s.zsxqService.PostComment(ctx, topicID, content)
	if err != nil {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: "发表评论失败: " + err.Error(),
			}},
			IsError: true,
		}
	}

	return &MCPToolResult{
		Content: []MCPContent{{
			Type: "text",
			Text: fmt.Sprintf("✅ %s", result.Message),
		}},
	}
}

// handleLikeTopic 处理点赞主题
func (s *AppServer) handleLikeTopic(ctx context.Context, topicID string) *MCPToolResult {
	logrus.Infof("MCP: 点赞主题 - 主题ID: %s", topicID)

	if topicID == "" {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: "点赞失败: 缺少topic_id参数",
			}},
			IsError: true,
		}
	}

	result, err := s.zsxqService.LikeTopic(ctx, topicID)
	if err != nil {
		return &MCPToolResult{
			Content: []MCPContent{{
				Type: "text",
				Text: "点赞失败: " + err.Error(),
			}},
			IsError: true,
		}
	}

	return &MCPToolResult{
		Content: []MCPContent{{
			Type: "text",
			Text: fmt.Sprintf("✅ %s", result.Message),
		}},
	}
}
