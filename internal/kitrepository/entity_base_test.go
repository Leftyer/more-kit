/* entity_base_test.go 实体形状校验：缺基础字段必须报错而不是 panic by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"context"
	"errors"
	"strings"
	"testing"
)

/* badBase 缺 Id 的非标准基础字段，用来模拟宿主实体写错字段名 */
type badBase struct {
	CTime     string `db:"ctime"`
	UTime     string `db:"utime"`
	IsDeleted int    `db:"isdeleted"`
}

/* badEntity 内嵌了名为 BaseEntity 但字段不全的实体 */
type badEntity struct {
	BaseEntity badBase
	Name       string `db:"name"`
}

/* TestAddRejectsIncompleteBaseEntity 缺 Id 的实体在新增时必须返回 ErrEntityBase，不能走到反射 panic by:Leftyer dt:2024-08-06 */
func TestAddRejectsIncompleteBaseEntity(t *testing.T) {
	repo := BaseRepo[badEntity](nil, "t_bad", func(struct{}, *strings.Builder) ([]any, error) { return nil, nil })
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("缺 Id 的实体应返回错误而非 panic: %v", r)
		}
	}()
	if err := repo.Add(context.Background(), &badEntity{}); !errors.Is(err, ErrEntityBase) {
		t.Fatalf("应返回 ErrEntityBase，实际 %v", err)
	}
}
