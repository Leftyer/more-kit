/** kitrepository_scan_test.go 多行扫描不复用目标、内嵌审计字段与 NULL 列 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"strconv"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitschema"
)

/** TestKitRepositoryScanRowsIndependent 两行结果必须各自独立，后一行不能覆盖前一行 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryScanRowsIndependent(t *testing.T) {
	db := useTempDB(t, `scanrows`, kitschema.SQLForTable(`sys_user`)...)
	ctx := kitrepository.SystemContext(context.Background())
	for i, account := range []string{`first`, `second`} {
		if _, err := db.Exec(ctx, `INSERT INTO sys_user (id, ctime, utime, isdeleted, remark, accountno, phone, accountpwd, avatar, isactive, accounttype, wkno) VALUES ($1, $2, $3, 0, NULL, $4, $5, 'hash', NULL, 1, 3, NULL)`, `u`+strconv.Itoa(i), `2024-08-06 10:00:0`+strconv.Itoa(i), `2024-08-06 10:00:00`, account, `1380000000`+strconv.Itoa(i)); err != nil {
			t.Fatalf(`插入 %s 失败: %v`, account, err)
		}
	}
	list, err := kitrepository.SysUserRepo(db).GetList(ctx, kitrepository.SysUserDto{})
	if err != nil || len(list) != 2 || list[0].AccountNo != `second` || list[1].AccountNo != `first` || list[0].Id == list[1].Id {
		t.Fatalf(`两行扫描互相覆盖或顺序错误: %+v %v`, list, err)
	}
	for _, user := range list {
		if user.Remark != `` || user.Avatar != `` || user.WkNo != `` {
			t.Fatalf(`NULL 列应落为空串: %+v`, user)
		}
	}
}
