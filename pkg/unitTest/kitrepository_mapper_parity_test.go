/** kitrepository_mapper_parity_test.go 仓储全部实体→DTO 经字段直搬后与 copier 结果逐字段相同 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/jinzhu/copier"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
)

/** fillProbe 用反射把标量字段填成非零值，逐字段比对才不是空对空 by:Leftyer dt:2024-08-06 */
func fillProbe(v reflect.Value, seed int) {
	if !v.CanSet() {
		return
	}
	switch v.Kind() {
	case reflect.Struct:
		for _, field := range v.Fields() {
			fillProbe(field, seed)
		}
	case reflect.String:
		v.SetString(fmt.Sprintf(`v%d`, seed))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(int64(seed))
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Slice:
		if v.Type().Elem().Kind() == reflect.String {
			v.Set(reflect.ValueOf([]string{fmt.Sprintf(`s%d`, seed)}))
		}
	}
}

/** assertRepoParity 直搬结果必须与 copier 基线完全一致 by:Leftyer dt:2024-08-06 */
func assertRepoParity[T any, D any](t *testing.T, seed int) {
	t.Helper()
	var src T
	fillProbe(reflect.ValueOf(&src).Elem(), seed)
	got := kitmapper.MapperSingle[T, D](src)
	var want D
	if err := copier.Copy(&want, src); err != nil {
		t.Fatalf(`%T→%T copier 基线失败: %v`, src, want, err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%T→%T 直搬与 copier 不一致:\n got=%+v\nwant=%+v", src, want, got, want)
	}
}

/** TestKitRepositoryMapperParity 覆盖仓储层全部实体→DTO 类型对 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryMapperParity(t *testing.T) {
	t.Run(`SysUser`, func(t *testing.T) { assertRepoParity[kitrepository.SysUser, kitrepository.SysUserDto](t, 1) })
	t.Run(`SysLog`, func(t *testing.T) { assertRepoParity[kitrepository.SysLog, kitrepository.SysLogDto](t, 2) })
	t.Run(`SysCategory`, func(t *testing.T) { assertRepoParity[kitrepository.SysCategory, kitrepository.SysCategoryDto](t, 3) })
	t.Run(`SysDict`, func(t *testing.T) { assertRepoParity[kitrepository.SysDict, kitrepository.SysDictDto](t, 4) })
	t.Run(`SysOrg`, func(t *testing.T) { assertRepoParity[kitrepository.SysOrg, kitrepository.SysOrgDto](t, 5) })
	t.Run(`SysRole`, func(t *testing.T) { assertRepoParity[kitrepository.SysRole, kitrepository.SysRoleDto](t, 6) })
	t.Run(`SysAction`, func(t *testing.T) { assertRepoParity[kitrepository.SysAction, kitrepository.SysActionDto](t, 7) })
	t.Run(`SysRolePermis`, func(t *testing.T) {
		assertRepoParity[kitrepository.SysRolePermis, kitrepository.SysRolePermisDto](t, 8)
	})
	t.Run(`SysUserOrgRole`, func(t *testing.T) {
		assertRepoParity[kitrepository.SysUserOrgRole, kitrepository.SysUserOrgRoleDto](t, 9)
	})
	t.Run(`BizApproval`, func(t *testing.T) { assertRepoParity[kitrepository.BizApproval, kitrepository.BizApprovalDto](t, 10) })
	t.Run(`BizApprovalFlow`, func(t *testing.T) {
		assertRepoParity[kitrepository.BizApprovalFlow, kitrepository.BizApprovalFlowDto](t, 11)
	})
	t.Run(`BizApprovalFlowNode`, func(t *testing.T) {
		assertRepoParity[kitrepository.BizApprovalFlowNode, kitrepository.BizApprovalFlowNodeDto](t, 12)
	})
	t.Run(`BizApprovalRecord`, func(t *testing.T) {
		assertRepoParity[kitrepository.BizApprovalRecord, kitrepository.BizApprovalRecordDto](t, 13)
	})
	t.Run(`BizApprovalTask`, func(t *testing.T) {
		assertRepoParity[kitrepository.BizApprovalTask, kitrepository.BizApprovalTaskDto](t, 14)
	})
}

/** BenchmarkKitRepositoryMapperBatchSysLog 列表页最常见的一对：200 行审计日志转 DTO by:Leftyer dt:2024-08-06 */
func BenchmarkKitRepositoryMapperBatchSysLog(b *testing.B) {
	src := make([]kitrepository.SysLog, 200)
	for i := range src {
		src[i].Id, src[i].LogTitle, src[i].LogDescription = `3f1b2c4d-0000-4000-8000-000000000001`, `登录成功`, `管理员在 10.0.0.8 完成登录`
		src[i].Operator, src[i].CTime, src[i].LogLevel = `管理员`, `2024-08-06 10:00:00`, 2
	}
	b.ResetTimer()
	for b.Loop() {
		_ = kitmapper.MapperBatch[kitrepository.SysLog, kitrepository.SysLogDto](src)
	}
}
