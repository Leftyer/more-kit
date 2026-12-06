/** kitllm_resolver.go 模型角色路由与重复配置校验 by:Leftyer dt:2024-08-06 */

package kitllm

import (
	"context"
	"fmt"
)

/** ResolvedModel 角色解析结果；Entry 为整条模型配置，调用方无需再按角色查表 by:Leftyer dt:2024-08-06 */
type ResolvedModel struct {
	Entry ModelEntry
}

/** Resolver 模型解析器 by:Leftyer dt:2024-08-06 */
type Resolver struct {
	byRole map[string]ResolvedModel
}

/** NewResolver 装配内存路由，不访问模型服务；可用性由单项验证或执行前检查确认 by:Leftyer dt:2024-08-06 */
func NewResolver(_ context.Context, models []ModelEntry) (*Resolver, error) {
	r := &Resolver{byRole: make(map[string]ResolvedModel)}
	for _, m := range models {
		for _, role := range m.Roles {
			if existing, ok := r.byRole[role]; ok {
				return nil, fmt.Errorf(`resolver: 角色 %q 重复配置，模型 %q 与 %q 冲突`, role, existing.Entry.Name, m.Name)
			}
			r.byRole[role] = ResolvedModel{Entry: m}
		}
	}
	return r, nil
}

/** ForRole 未配置的角色直接返回错误，不回落到默认模型 by:Leftyer dt:2024-08-06 */
func (r *Resolver) ForRole(role string) (ResolvedModel, error) {
	m, ok := r.byRole[role]
	if !ok {
		return ResolvedModel{}, fmt.Errorf(`resolver: 角色 %q 未配置模型`, role)
	}
	return m, nil
}
