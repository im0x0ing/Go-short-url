package short_url

import (
	"errors"
	"short_url/base"
	"short_url/base/tool"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Links struct {
	Id         uint   `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	Url        string `gorm:"type:varchar(200);uniqueIndex:links_UN;not null;column:url" json:"url"`
	Keyword    string `gorm:"type:varchar(50);uniqueIndex:links_keyword;not null;column:keyword" json:"keyword"`
	Status     int    `gorm:"type:tinyint(1);not null;column:status;comment:'1系统分配 2用户自定义'" json:"status"`
	CreateTime int64  `gorm:"column:create_time" json:"create_time"`
	UpdateTime int64  `gorm:"column:update_time" json:"update_time"`
}

// TableName 指定表名（GORM会自动推断，但显式指定更清晰）
func (Links) TableName() string {
	return "links"
}

// 生成短链接地址
// status 1系统分配 2用户自定义
func (s *service) CreateLinks(url, key string, status int) (string, error) {
	var (
		err     error
		order   int64
		links   *Links
		keyword string
	)
	//先判断存在该短码没
	if links, err = s.GetLinksByUrl(url); err != nil {
		tool.GetLogger().Error("[CreateLinks] GetLinksByUrl", zap.Error(err))
		return keyword, err
	}
	if links != nil { //存在直接返回
		return links.Keyword, nil
	}
	if status == base.LINKS_CREATE_SYSTEM {
		if order, err = s.sequence.GetBorrowOrder(); err != nil {
			tool.GetLogger().Error("[CreateLinks] GetBorrowOrder", zap.Error(err))
			return keyword, err
		}
		keyword = tool.TenToAny(int(order), 62)
	} else if status == base.LINKS_CREATE_CUSTOM {
		//判断该keyword是否存在
		if links, err = s.GetLinksByKeyword(key); err != nil {
			tool.GetLogger().Error("[CreateLinks] GetLinksByKeyword", zap.Error(err))
			return keyword, err
		}
		if links != nil { //存在直接返回
			return keyword, errors.New("already exists")
		}
		keyword = key
	} else {
		tool.GetLogger().Warn("[CreateLinks] undefined", zap.Any("status", status))
		return keyword, errors.New("undefined")
	}
	links = new(Links)
	links.Status = status
	links.Keyword = keyword
	links.CreateTime = tool.GetTime()
	links.UpdateTime = tool.GetTime()
	links.Url = url
	if err = s.m.Create(links).Error; err != nil {
		tool.GetLogger().Error("[CreateLinks] Create", zap.Error(err))
		return keyword, err
	}
	return keyword, nil
}

func (s *service) GetLinksByUrl(url string) (*Links, error) {
	var (
		err   error
		links = &Links{}
	)
	err = s.m.Where("url = ?", url).First(links).Error
	if err != nil {
		// 记录未找到不是错误，返回nil表示未找到
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		// 其他错误才是真正的错误
		tool.GetLogger().Error("[GetLinksByUrl] Where", zap.Error(err))
		return nil, err
	}
	return links, nil
}

func (s *service) GetLinksByKeyword(keyword string) (*Links, error) {
	var (
		err   error
		links = &Links{}
	)
	err = s.m.Where("keyword = ?", keyword).First(links).Error
	if err != nil {
		// 记录未找到不是错误，返回nil表示未找到
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		// 其他错误才是真正的错误
		tool.GetLogger().Error("[GetLinksByKeyword] Where", zap.Error(err))
		return nil, err
	}
	return links, nil
}
