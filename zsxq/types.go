package zsxq

// Feed 通用信息类型（兼容）
type Feed = Topic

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

// Group 星球信息
type Group struct {
	GroupID     string `json:"group_id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	MemberCount int    `json:"member_count,omitempty"`
	TopicCount  int    `json:"topic_count,omitempty"`
	Avatar      string `json:"avatar,omitempty"`
}

// Author 作者信息
type Author struct {
	UserID  string `json:"user_id"`
	Name    string `json:"name"`
	Avatar  string `json:"avatar,omitempty"`
	IsOwner bool   `json:"is_owner,omitempty"`
	IsAdmin bool   `json:"is_admin,omitempty"`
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

// TopicDetail 主题详情
type TopicDetail struct {
	Topic         Topic     `json:"topic"`
	Comments      []Comment `json:"comments"`
	ReadingCount  int       `json:"reading_count,omitempty"`
	ReadersCount  int       `json:"readers_count,omitempty"`
	Sticky        bool      `json:"sticky,omitempty"`
	AnswerContent string    `json:"answer_content,omitempty"` // Q&A 类型的回答内容
	AnswerAuthor  Author    `json:"answer_author,omitempty"`  // Q&A 类型的回答者
}

// PublishContent 发布内容
type PublishContent struct {
	GroupID    string   `json:"group_id"`
	Type       string   `json:"type"` // talk/question
	Content    string   `json:"content"`
	ImagePaths []string `json:"image_paths,omitempty"`
}
