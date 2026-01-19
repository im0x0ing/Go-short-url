package sequence

import (
	"short_url/base"
	"short_url/base/tool"
)

func (s *service) GetBorrowOrder() (int64, error) {
	// 直接使用INCR的返回值，避免并发冲突和二次网络请求
	result := s.r.Incr(base.REDIS_SEQUENCE_GENERATOR)
	if result.Err() != nil {
		tool.GetLogger().Error("[GetBorrowOrder] s.r.Incr " + base.REDIS_SEQUENCE_GENERATOR)
		return 0, result.Err()
	}

	// INCR命令本身就返回自增后的值，无需再GET
	return result.Val(), nil
}
