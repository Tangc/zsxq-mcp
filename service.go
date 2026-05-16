package main

import (
	"context"
	"encoding/json"

	"github.com/go-rod/rod"
	"github.com/sirupsen/logrus"
	"github.com/Tangc/zsxq-mcp/browser"
	"github.com/Tangc/zsxq-mcp/configs"
	"github.com/Tangc/zsxq-mcp/cookies"
	"github.com/Tangc/zsxq-mcp/zsxq"
	"github.com/xpzouying/headless_browser"
)

// ZsxqService 知识星球业务服务
type ZsxqService struct{}

// NewZsxqService 创建知识星球服务实例
func NewZsxqService() *ZsxqService {
	return &ZsxqService{}
}

// DeleteCookies 删除 cookies 文件，用于登录重置
func (s *ZsxqService) DeleteCookies(ctx context.Context) error {
	cookiePath := cookies.GetCookiesFilePath()
	cookieLoader := cookies.NewLoadCookie(cookiePath)
	return cookieLoader.DeleteCookies()
}

// CheckLoginStatus 检查登录状态
func (s *ZsxqService) CheckLoginStatus(ctx context.Context) (*LoginStatusResponse, error) {
	b := newBrowser()
	defer b.Close()

	page := b.NewPage()
	defer page.Close()

	loginAction := zsxq.NewLogin(page)

	isLoggedIn, err := loginAction.CheckLoginStatus(ctx)
	if err != nil {
		return nil, err
	}

	response := &LoginStatusResponse{
		IsLoggedIn: isLoggedIn,
		Username:   configs.Username,
	}

	return response, nil
}

// GetLoginQrcode 获取登录的扫码二维码
func (s *ZsxqService) GetLoginQrcode(ctx context.Context) (*LoginQrcodeResponse, error) {
	b := newBrowser()
	page := b.NewPage()

	deferFunc := func() {
		_ = page.Close()
		b.Close()
	}

	loginAction := zsxq.NewLogin(page)

	img, loggedIn, err := loginAction.FetchQrcodeImage(ctx)
	if err != nil || loggedIn {
		defer deferFunc()
	}
	if err != nil {
		return nil, err
	}

	timeout := "4m"

	if !loggedIn {
		go func() {
			ctxTimeout, cancel := context.WithTimeout(context.Background(), 4*60*1000000000) // 4分钟
			defer cancel()
			defer deferFunc()

			if loginAction.WaitForLogin(ctxTimeout) {
				if er := saveCookies(page); er != nil {
					logrus.Errorf("failed to save cookies: %v", er)
				}
			}
		}()
	}

	return &LoginQrcodeResponse{
		Timeout:    timeout,
		Img:        img,
		IsLoggedIn: loggedIn,
	}, nil
}

// ListGroups 获取星球列表
func (s *ZsxqService) ListGroups(ctx context.Context) (*GroupsListResponse, error) {
	b := newBrowser()
	defer b.Close()

	page := b.NewPage()
	defer page.Close()

	action := zsxq.NewGroupsAction(page)

	groups, err := action.GetGroupsList(ctx)
	if err != nil {
		return nil, err
	}

	// 转换类型
	var resultGroups []Group
	for _, g := range groups {
		resultGroups = append(resultGroups, Group{
			GroupID:     g.GroupID,
			Name:        g.Name,
			Description: g.Description,
			MemberCount: g.MemberCount,
			TopicCount:  g.TopicCount,
			Avatar:      g.Avatar,
		})
	}

	return &GroupsListResponse{
		Groups: resultGroups,
		Count:  len(resultGroups),
	}, nil
}

// ListTopics 获取星球内主题列表
func (s *ZsxqService) ListTopics(ctx context.Context, groupID string) (*TopicsListResponse, error) {
	b := newBrowser()
	defer b.Close()

	page := b.NewPage()
	defer page.Close()

	action := zsxq.NewTopicsAction(page)

	topics, err := action.GetTopicsList(ctx, groupID)
	if err != nil {
		return nil, err
	}

	// 转换类型
	var resultTopics []Topic
	for _, t := range topics {
		resultTopics = append(resultTopics, Topic{
			TopicID:      t.TopicID,
			GroupID:      t.GroupID,
			Type:         t.Type,
			Title:        t.Title,
			Content:      t.Content,
			Images:       t.Images,
			Author:       Author(t.Author),
			CreateTime:   t.CreateTime,
			LikeCount:    t.LikeCount,
			CommentCount: t.CommentCount,
			RewardCount:  t.RewardCount,
			Digested:     t.Digested,
		})
	}

	return &TopicsListResponse{
		Topics: resultTopics,
		Count:  len(resultTopics),
	}, nil
}

// GetTopicDetail 获取主题详情
func (s *ZsxqService) GetTopicDetail(ctx context.Context, topicID string) (*TopicDetailResponse, error) {
	b := newBrowser()
	defer b.Close()

	page := b.NewPage()
	defer page.Close()

	action := zsxq.NewTopicsAction(page)

	detail, err := action.GetTopicDetail(ctx, topicID)
	if err != nil {
		return nil, err
	}

	// 转换类型
	var comments []Comment
	for _, c := range detail.Comments {
		comments = append(comments, Comment{
			CommentID:  c.CommentID,
			Content:    c.Content,
			Author:     Author(c.Author),
			CreateTime: c.CreateTime,
			LikeCount:  c.LikeCount,
		})
	}

	return &TopicDetailResponse{
		Topic: Topic{
			TopicID:      detail.Topic.TopicID,
			GroupID:      detail.Topic.GroupID,
			Type:         detail.Topic.Type,
			Title:        detail.Topic.Title,
			Content:      detail.Topic.Content,
			Images:       detail.Topic.Images,
			Author:       Author(detail.Topic.Author),
			CreateTime:   detail.Topic.CreateTime,
			LikeCount:    detail.Topic.LikeCount,
			CommentCount: detail.Topic.CommentCount,
			RewardCount:  detail.Topic.RewardCount,
			Digested:     detail.Topic.Digested,
		},
		Comments:      comments,
		AnswerContent: detail.AnswerContent,
		AnswerAuthor:  Author(detail.AnswerAuthor),
	}, nil
}

// SearchTopics 搜索主题
func (s *ZsxqService) SearchTopics(ctx context.Context, groupID, keyword string) (*TopicsListResponse, error) {
	b := newBrowser()
	defer b.Close()

	page := b.NewPage()
	defer page.Close()

	action := zsxq.NewTopicsAction(page)

	topics, err := action.SearchTopics(ctx, groupID, keyword)
	if err != nil {
		return nil, err
	}

	// 转换类型
	var resultTopics []Topic
	for _, t := range topics {
		resultTopics = append(resultTopics, Topic{
			TopicID:      t.TopicID,
			GroupID:      t.GroupID,
			Type:         t.Type,
			Title:        t.Title,
			Content:      t.Content,
			Images:       t.Images,
			Author:       Author(t.Author),
			CreateTime:   t.CreateTime,
			LikeCount:    t.LikeCount,
			CommentCount: t.CommentCount,
			RewardCount:  t.RewardCount,
			Digested:     t.Digested,
		})
	}

	return &TopicsListResponse{
		Topics: resultTopics,
		Count:  len(resultTopics),
	}, nil
}

// PublishContent 发布内容
func (s *ZsxqService) PublishContent(ctx context.Context, req *PublishRequest) (*PublishResponse, error) {
	b := newBrowser()
	defer b.Close()

	page := b.NewPage()
	defer page.Close()

	action := zsxq.NewPublishAction(page)

	content := zsxq.PublishContent{
		GroupID:    req.GroupID,
		Type:       req.Type,
		Content:    req.Content,
		ImagePaths: req.Images,
	}

	err := action.Publish(ctx, content)
	if err != nil {
		return nil, err
	}

	return &PublishResponse{
		Status: "发布完成",
	}, nil
}

// PostComment 发表评论
func (s *ZsxqService) PostComment(ctx context.Context, topicID, content string) (*CommentResponse, error) {
	b := newBrowser()
	defer b.Close()

	page := b.NewPage()
	defer page.Close()

	action := zsxq.NewCommentAction(page)

	err := action.PostComment(ctx, topicID, content)
	if err != nil {
		return nil, err
	}

	return &CommentResponse{
		Success: true,
		Message: "评论发表成功",
	}, nil
}

// LikeTopic 点赞主题
func (s *ZsxqService) LikeTopic(ctx context.Context, topicID string) (*ActionResult, error) {
	b := newBrowser()
	defer b.Close()

	page := b.NewPage()
	defer page.Close()

	action := zsxq.NewCommentAction(page)

	err := action.LikeTopic(ctx, topicID)
	if err != nil {
		return nil, err
	}

	return &ActionResult{
		Success: true,
		Message: "点赞成功",
	}, nil
}

func newBrowser() *headless_browser.Browser {
	return browser.NewBrowser(configs.IsHeadless(), browser.WithBinPath(configs.GetBinPath()))
}

func saveCookies(page *rod.Page) error {
	cks, err := page.Browser().GetCookies()
	if err != nil {
		return err
	}

	data, err := json.Marshal(cks)
	if err != nil {
		return err
	}

	cookieLoader := cookies.NewLoadCookie(cookies.GetCookiesFilePath())
	return cookieLoader.SaveCookies(data)
}
