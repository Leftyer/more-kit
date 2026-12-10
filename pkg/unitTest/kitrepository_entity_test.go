/** kitrepository_entity_test.go 实体形状校验：缺基础字段必须报错而不是 panic by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"errors"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
)

/** repoBadBase 缺 Id 的非标准基础字段，模拟宿主实体写错字段名 by:Leftyer dt:2024-08-06 */
type repoBadBase struct {
	CTime     string `db:"ctime"`
	UTime     string `db:"utime"`
	IsDeleted int    `db:"isdeleted"`
}

/** repoBadEntity 内嵌了名为 BaseEntity 但字段不全的实体 by:Leftyer dt:2024-08-06 */
type repoBadEntity struct {
	BaseEntity repoBadBase
	Name       string `db:"name"`
}

/** TestKitRepositoryAddRejectsIncompleteBase 缺 Id 的实体在新增时必须返回 ErrEntityBase，不能反射 panic by:Leftyer dt:2024-08-06 */
func TestKitRepositoryAddRejectsIncompleteBase(t *testing.T) {
	repo := kitrepository.BaseRepo[repoBadEntity](nil, `t_bad`, func(struct{}, *strings.Builder) ([]any, error) { return nil, nil })
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf(`缺 Id 的实体应返回错误而非 panic: %v`, r)
		}
	}()
	if err := repo.Add(kitrepository.SystemContext(context.Background()), &repoBadEntity{}); !errors.Is(err, kitrepository.ErrEntityBase) {
		t.Fatalf(`应返回 ErrEntityBase，实际 %v`, err)
	}
}
