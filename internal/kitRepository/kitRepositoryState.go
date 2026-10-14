/* kitRepositoryState.go 仓储共享状态（数据库句柄，由宿主应用注入） */

package kitRepository

import "gitee.com/Leftyer/more-kit/internal/kitDB"

/* 全局数据库管理器实例 */
var (
	DBManager   kitDB.DBer /* sqlite */
	PGDBManager kitDB.DBer /* postgresql */
)

/* SetDBManager 注入 sqlite 数据库句柄 */
func SetDBManager(db kitDB.DBer) { DBManager = db }

/* SetPGDBManager 注入 postgresql 数据库句柄 */
func SetPGDBManager(db kitDB.DBer) { PGDBManager = db }
