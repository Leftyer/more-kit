/* mapper_parity_test.go 包内验证：真实实体→DTO 经字段直搬后与 copier 结果逐字段相同 by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/jinzhu/copier"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
)

/* fillProbe 用反射把标量字段填成非零值，逐字段比对才不是空对空 by:Leftyer dt:2024-08-06 */
func fillProbe(v reflect.Value, seed int) {
	switch v.Kind() {
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Field(i).CanSet() {
				fillProbe(v.Field(i), seed)
			}
		}
	case reflect.String:
		if v.CanSet() {
			v.SetString(fmt.Sprintf("v%d", seed))
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if v.CanSet() {
			v.SetInt(int64(seed))
		}
	case reflect.Bool:
		if v.CanSet() {
			v.SetBool(true)
		}
	case reflect.Slice:
		/* 切片也填上，才能发现"被当成查询槽位跳过"的差异 */
		if v.CanSet() && v.Type().Elem().Kind() == reflect.String {
			v.Set(reflect.ValueOf([]string{fmt.Sprintf("s%d", seed)}))
		}
	}
}

/* assertParity 直搬结果必须与 copier 基线完全一致 by:Leftyer dt:2024-08-06 */
func assertParity[T any, D any](t *testing.T, src T) {
	got := kitmapper.MapperSingle[T, D](src)
	var want D
	if err := copier.Copy(&want, src); err != nil {
		t.Fatalf("%T→%T copier 基线失败: %v", src, want, err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%T→%T 直搬与 copier 不一致:\n got=%+v\nwant=%+v", src, want, got, want)
	}
}

/* TestMapperParityAllDtoPairs 覆盖仓储层全部实体→DTO 类型对 by:Leftyer dt:2024-08-06 */
func TestMapperParityAllDtoPairs(t *testing.T) {
	t.Run("SysUser", func(t *testing.T) {
		v := SysUser{}
		fillProbe(reflect.ValueOf(&v).Elem(), 1)
		assertParity[SysUser, SysUserDto](t, v)
	})
	t.Run("SysLog", func(t *testing.T) {
		v := SysLog{}
		fillProbe(reflect.ValueOf(&v).Elem(), 2)
		assertParity[SysLog, SysLogDto](t, v)
	})
	t.Run("SysCategory", func(t *testing.T) {
		v := SysCategory{}
		fillProbe(reflect.ValueOf(&v).Elem(), 3)
		assertParity[SysCategory, SysCategoryDto](t, v)
	})
	t.Run("SysDict", func(t *testing.T) {
		v := SysDict{}
		fillProbe(reflect.ValueOf(&v).Elem(), 4)
		assertParity[SysDict, SysDictDto](t, v)
	})
	t.Run("SysOrg", func(t *testing.T) {
		v := SysOrg{}
		fillProbe(reflect.ValueOf(&v).Elem(), 5)
		assertParity[SysOrg, SysOrgDto](t, v)
	})
	t.Run("SysRole", func(t *testing.T) {
		v := SysRole{}
		fillProbe(reflect.ValueOf(&v).Elem(), 6)
		assertParity[SysRole, SysRoleDto](t, v)
	})
	t.Run("SysAction", func(t *testing.T) {
		v := SysAction{}
		fillProbe(reflect.ValueOf(&v).Elem(), 7)
		assertParity[SysAction, SysActionDto](t, v)
	})
	t.Run("SysRolePermis", func(t *testing.T) {
		v := SysRolePermis{}
		fillProbe(reflect.ValueOf(&v).Elem(), 8)
		assertParity[SysRolePermis, SysRolePermisDto](t, v)
	})
	t.Run("SysUserOrgRole", func(t *testing.T) {
		v := SysUserOrgRole{}
		fillProbe(reflect.ValueOf(&v).Elem(), 9)
		assertParity[SysUserOrgRole, SysUserOrgRoleDto](t, v)
	})
	t.Run("BizApproval", func(t *testing.T) {
		v := BizApproval{}
		fillProbe(reflect.ValueOf(&v).Elem(), 10)
		assertParity[BizApproval, BizApprovalDto](t, v)
	})
	t.Run("BizApprovalFlow", func(t *testing.T) {
		v := BizApprovalFlow{}
		fillProbe(reflect.ValueOf(&v).Elem(), 11)
		assertParity[BizApprovalFlow, BizApprovalFlowDto](t, v)
	})
	t.Run("BizApprovalFlowNode", func(t *testing.T) {
		v := BizApprovalFlowNode{}
		fillProbe(reflect.ValueOf(&v).Elem(), 12)
		assertParity[BizApprovalFlowNode, BizApprovalFlowNodeDto](t, v)
	})
	t.Run("BizApprovalRecord", func(t *testing.T) {
		v := BizApprovalRecord{}
		fillProbe(reflect.ValueOf(&v).Elem(), 13)
		assertParity[BizApprovalRecord, BizApprovalRecordDto](t, v)
	})
	t.Run("BizApprovalTask", func(t *testing.T) {
		v := BizApprovalTask{}
		fillProbe(reflect.ValueOf(&v).Elem(), 14)
		assertParity[BizApprovalTask, BizApprovalTaskDto](t, v)
	})
}

/* BenchmarkMapperBatchSysLog 列表页最常见的一对：200 行审计日志转 DTO by:Leftyer dt:2024-08-06 */
func BenchmarkMapperBatchSysLog(b *testing.B) {
	src := make([]SysLog, 200)
	for i := range src {
		src[i].Id = "3f1b2c4d-0000-4000-8000-000000000001"
		src[i].LogTitle, src[i].LogDescription = "登录成功", "管理员在 10.0.0.8 完成登录"
		src[i].Operator, src[i].CTime, src[i].LogLevel = "管理员", "2024-08-06 10:00:00", 2
	}
	b.ResetTimer()
	for b.Loop() {
		_ = kitmapper.MapperBatch[SysLog, SysLogDto](src)
	}
}
