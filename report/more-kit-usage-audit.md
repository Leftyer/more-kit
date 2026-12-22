# more-kit 导出符号五源用量审计

由 `tools/audit-usage.ps1` 生成。五源：19 宿主仓 Go 代码 / 宿主前端 TS / more-api `handlers` 路由注册 / `cmd` 示例 / `pkg/unitTest` 单测。

符号总数：1019

| 判定 | 数量 |
| --- | --- |
| 单测在用 | 493 |
| 零引用 | 125 |
| 路由在用 | 116 |
| 前端绑定在用 | 60 |
| 示例在用 | 4 |
| 宿主Go在用 | 221 |

## 零引用符号（唯一可进入删除候选的集合）

| 符号 | 类型 | 位置 |
| --- | --- | --- |
| AesCbcDecrypt | func | internal\kitencryption\kitencryption.go |
| AesCbcEncrypt | func | internal\kitencryption\kitencryption.go |
| AesGcmDecrypt | func | internal\kitencryption\kitencryption.go |
| AesGcmEncrypt | func | internal\kitencryption\kitencryption.go |
| ApprovalFlagOn | func | pkg\morekit\morekit_approval_switch.go |
| Arg | method | internal\kitrepository\kitrepository.go |
| AssetHandler | func | shell\asset.go |
| Base64Decode | func | internal\kitencryption\kitencryption.go |
| Base64Encode | func | internal\kitencryption\kitencryption.go |
| Base64URLDecode | func | internal\kitencryption\kitencryption.go |
| Base64URLEncode | func | internal\kitencryption\kitencryption.go |
| BaseIdEntity | type | internal\kitutility\kitutility.go |
| BasePageEntity | type | internal\kitutility\kitutility.go |
| BcryptVerify | func | internal\kitencryption\kitencryption.go |
| BcryptVerifyE | func | internal\kitencryption\kitencryption.go |
| BizApprovalEnrichInfo | func | internal\kitrepository\biz_approval.go |
| BizApprovalFlowEnrichInfo | func | internal\kitrepository\biz_approval_flow.go |
| BizApprovalFlowNodeEnrichInfo | func | internal\kitrepository\biz_approval_flow_node.go |
| BizApprovalRecordEnrichInfo | func | internal\kitrepository\biz_approval_record.go |
| BizApprovalTaskEnrichInfo | func | internal\kitrepository\biz_approval_task.go |
| BodyLimit | func | http\engine.go |
| BootstrapResult | type | pkg\morekit\morekit_bootstrap.go |
| BuildCORS | func | http\cors.go |
| ChatResult | type | internal\kitllm\kitllm.go |
| Checkpoint | func | internal\kitdb\sqlite.go |
| CleanSysUserPwd | func | internal\kitrepository\sys_user.go |
| ClearFolder | func | internal\kitfile\kitfile.go |
| ColumnTypeOfMeta | func | internal\kitdb\kitdb.go |
| ColumnTypeOfValue | func | internal\kitdb\kitdb.go |
| ContainsPlaceholder | func | internal\kittextedit\kittextedit.go |
| CopyFile | func | internal\kitfile\kitfile.go |
| CopyFileBuffered | func | internal\kitfile\kitfile.go |
| CopyFolder | func | internal\kitfile\kitfile.go |
| CurrentOperatorID | func | internal\kitrepository\crud.go |
| DBInitSchema | func | pkg\morekit\morekit_schema.go |
| DesDecrypt | func | internal\kitencryption\kitencryption.go |
| DesEncrypt | func | internal\kitencryption\kitencryption.go |
| EncMachineKeyHex | func | pkg\morekit\morekit_encryption.go |
| FileEdits | type | internal\kittextedit\kittextedit_project.go |
| FindGoCommand | func | internal\kitlang\kitlang.go |
| FunctionCall | type | internal\kitllm\kitllm.go |
| GetBIOSUUID | func | internal\kitdevice\kitdevice.go |
| GetBootTime | func | internal\kitdevice\kitdevice.go |
| GetCPUCores | func | internal\kitdevice\kitdevice.go |
| GetCPUName | func | internal\kitdevice\kitdevice.go |
| GetDefaultIP | func | internal\kitdevice\kitdevice.go |
| GetDiskTotalGB | func | internal\kitdevice\kitdevice.go |
| GetMemoryGB | func | internal\kitdevice\kitdevice.go |
| HmacSha256Str | func | internal\kitencryption\kitencryption.go |
| HmacSha512Str | func | internal\kitencryption\kitencryption.go |
| IBizApprovalFlowNodeRepo | type | internal\kitrepository\biz_approval_flow_node.go |
| IBizApprovalFlowRepo | type | internal\kitrepository\biz_approval_flow.go |
| IBizApprovalRecordRepo | type | internal\kitrepository\biz_approval_record.go |
| IBizApprovalRepo | type | internal\kitrepository\biz_approval.go |
| IBizApprovalTaskRepo | type | internal\kitrepository\biz_approval_task.go |
| IgnoreRootsRole | func | internal\kitrepository\sys_role.go |
| ImportCategoryData | func | internal\kitrepository\category.go |
| InAny | method | internal\kitrepository\kitrepository.go |
| InitOnce | func | internal\kitsnapshot\kitsnapshot.go |
| Ints | method | internal\kitrepository\kitrepository.go |
| InvalidatePermisDict | func | pkg\morekit\morekit_service_sys_role_permis.go |
| IsLegacyKey | func | internal\kitencryption\kitencryption.go |
| IsPortActivate | func | internal\kitnetwork\kitnetwork.go |
| IsSystemContext | func | internal\kitrepository\crud.go |
| ISysActionRepo | type | internal\kitrepository\sys_action.go |
| ISysCategoryRepo | type | internal\kitrepository\sys_category.go |
| ISysDictRepo | type | internal\kitrepository\sys_dict.go |
| ISysLogRepo | type | internal\kitrepository\sys_log.go |
| ISysOrgRepo | type | internal\kitrepository\sys_org.go |
| ISysRolePermisRepo | type | internal\kitrepository\sys_role_permis.go |
| ISysRoleRepo | type | internal\kitrepository\sys_role.go |
| ISysUserOrgRoleRepo | type | internal\kitrepository\sys_user_org_role.go |
| ISysUserRepo | type | internal\kitrepository\sys_user.go |
| LangGoInstallCandidates | func | pkg\morekit\morekit_file.go |
| ListLoadedOllamaModels | func | internal\kitllm\kitllm_loaded.go |
| LogSql | func | internal\kitdb\kitdb.go |
| MachineKey | func | internal\kitencryption\kitencryption.go |
| MachineKeyHex | func | internal\kitencryption\kitencryption.go |
| Md5Str | func | internal\kitencryption\kitencryption.go |
| NewFile | func | internal\kitexcel\kitexcel.go |
| NewResolver | func | internal\kitllm\kitllm_resolver.go |
| NewSQLiteStore | func | internal\kitsnapshot\kitsnapshot_sqlite.go |
| NewWhere | func | internal\kitrepository\kitrepository.go |
| NewWhereFrom | func | internal\kitrepository\kitrepository.go |
| OpenBox | func | shell\shell.go |
| OrLike | method | internal\kitrepository\kitrepository.go |
| Placeholders | func | internal\kitdb\kitdb.go |
| PullProgress | type | internal\kitllm\kitllm.go |
| QueryAuditShadow | type | internal\kitutility\kitutility.go |
| ReadLargeFile | func | internal\kitfile\kitfile.go |
| ReadProjectTextFile | func | internal\kitfile\kitfile_safe.go |
| ReloadFeatureFlags | func | pkg\morekit\morekit_manager.go |
| ResolvedModel | type | internal\kitllm\kitllm_resolver.go |
| Resolver | type | internal\kitllm\kitllm_resolver.go |
| SafeAsset | func | http\spa.go |
| ScopeOf | func | internal\kitschema\kitschema.go |
| SetColWidth | func | internal\kitexcel\kitexcel.go |
| SetLogger | func | internal\kitllm\kitllm_install.go |
| SetRow | func | internal\kitexcel\kitexcel.go |
| Sha1Str | func | internal\kitencryption\kitencryption.go |
| Sha256Str | func | internal\kitencryption\kitencryption.go |
| Sha512Str | func | internal\kitencryption\kitencryption.go |
| ShouldFallback | func | shell\asset.go |
| SortedValues | func | internal\kitdb\kitdb.go |
| SPAHandler | func | shell\asset.go |
| SQLiteStore | type | internal\kitsnapshot\kitsnapshot_sqlite.go |
| Statement | type | internal\kitschema\kitschema.go |
| SysLogEnrichInfo | func | internal\kitrepository\sys_log.go |
| TestBuildCORS | func | http\morehttp_test.go |
| TestShouldFallback | func | shell\shell_test.go |
| TestSPAHandler | func | shell\shell_test.go |
| TestSPARoutes | func | http\morehttp_test.go |
| TestStandardServices | func | shell\shell_test.go |
| TestSwitchGate | func | http\morehttp_test.go |
| TextEditFileEdits | type | pkg\morekit\morekit_file.go |
| TokenUsage | type | internal\kitllm\kitllm.go |
| ToolCall | type | internal\kitllm\kitllm.go |
| ToolFunction | type | internal\kitllm\kitllm.go |
| UnmarshalYAML | method | internal\kityaml\kityaml.go |
| UploadResult | type | internal\kitfile\kitfile.go |
| UrlDecode | func | internal\kitencryption\kitencryption.go |
| UrlEncode | func | internal\kitencryption\kitencryption.go |
| ValidateAtPath | func | internal\kittextedit\kittextedit_validate.go |
| WriteAtomic | func | internal\kitfile\kitfile_atomic.go |
| WriteBytes | func | internal\kitexcel\kitexcel.go |

## 全量明细

| 符号 | 类型 | 判定 | 宿主Go | 前端TS | 宿主仓 | 本仓 | 位置 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| AddCategoryData | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitrepository\category.go |
| AddSysLog | method | 单测在用 | 0 | 0 |  | unitTest | pkg\morekit\morekit_service_sys_log.go |
| ApplyProject | func | 单测在用 | 0 | 0 |  | unitTest | internal\kittextedit\kittextedit_project.go |
| Argon2idHash | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitencryption\kitencryption.go |
| Argon2idVerify | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitencryption\kitencryption.go |
| BatchAddSysUserOrgRole | method | 单测在用 | 0 | 0 |  | unitTest | pkg\morekit\morekit_service_sys_user_org_role.go |
| BcryptHash | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitencryption\kitencryption.go |
| BenchmarkAppDataPath | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\template_test.go |
| BenchmarkBuildFileName | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| BenchmarkDateFormatDay | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\avatar_test.go |
| BenchmarkDeviceGetBIOSUUID | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| BenchmarkDeviceGetBootTime | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| BenchmarkDeviceGetCPUCores | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| BenchmarkDeviceGetCPUName | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| BenchmarkDeviceGetDefaultIP | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| BenchmarkDeviceGetDiskTotalGB | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| BenchmarkDeviceGetId | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| BenchmarkDeviceGetInfo | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| BenchmarkDeviceGetIPList | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| BenchmarkDeviceGetMACList | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| BenchmarkDeviceGetMemoryGB | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| BenchmarkDeviceGetName | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| BenchmarkDirExists | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| BenchmarkEncAesCbcDecrypt | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncAesCbcEncrypt | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncAesGcmDecrypt | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncAesGcmEncrypt | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncArgon2idHash | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncArgon2idVerify | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncBase64Decode | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncBase64Encode | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncBase64URLDecode | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncBase64URLEncode | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncBcryptHash | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncBcryptVerify | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncDesDecrypt | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncDesEncrypt | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncHmacSha256 | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncHmacSha512 | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncMd5 | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncRsaDecrypt | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncRsaEncrypt | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncRsaGenerateKey | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncRsaSign | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncRsaVerify | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncSha1 | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncSha256 | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncSha512 | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncUrlDecode | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkEncUrlEncode | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| BenchmarkFileCopy | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| BenchmarkFileRead | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| BenchmarkFileReadLarge | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| BenchmarkFileUpload | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| BenchmarkFileWrite | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| BenchmarkFolderClear | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| BenchmarkFolderCopy | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| BenchmarkGobRead | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| BenchmarkGobWrite | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| BenchmarkJsonRead | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| BenchmarkJsonWrite | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| BenchmarkKitMapperBatchScalar | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitmapper_test.go |
| BenchmarkKitRepositoryMapperBatchSysLog | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitmapper_test.go |
| BenchmarkKitRepositorySysDict | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\repository_service_test.go |
| BenchmarkMapperBatch | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\mapper_test.go |
| BenchmarkMapperSingle | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\mapper_test.go |
| BenchmarkNetworkGetFreePort | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\export_test.go |
| BenchmarkPathExists | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| BenchmarkPgsql | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\db_test.go |
| BenchmarkProcessStart | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| BenchmarkRepository | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\mapper_test.go |
| BenchmarkSqliteEnc | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\db_test.go |
| BenchmarkSqlitePlain | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\db_test.go |
| BenchmarkTplLoad | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\template_test.go |
| BizApprovalFlowNodeRepo | func | 单测在用 | 0 | 0 |  | cmd,unitTest | internal\kitrepository\biz_approval_flow_node.go |
| BizApprovalFlowRepo | func | 单测在用 | 0 | 0 |  | cmd,unitTest | internal\kitrepository\biz_approval_flow.go |
| BizApprovalRecordRepo | func | 单测在用 | 0 | 0 |  | cmd,unitTest | internal\kitrepository\biz_approval_record.go |
| BizApprovalRepo | func | 单测在用 | 0 | 0 |  | cmd,unitTest | internal\kitrepository\biz_approval.go |
| BizApprovalTaskRepo | func | 单测在用 | 0 | 0 |  | cmd,unitTest | internal\kitrepository\biz_approval_task.go |
| CategoryColumns | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitrepository\category.go |
| ChatStream | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitllm\kitllm_chat.go |
| ColumnInfo | type | 单测在用 | 0 | 0 |  | unitTest | internal\kitdb\kitdb.go |
| CompareVersion | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitutility\kitutility.go |
| CurrentUser | func | 单测在用 | 0 | 0 |  | unitTest | pkg\morekit\morekit_manager.go |
| DateFormatDay | func | 单测在用 | 0 | 0 |  | cmd,unitTest | internal\kitdate\kitdate.go |
| DBColumnType | func | 单测在用 | 0 | 0 |  | unitTest | pkg\morekit\morekit_storage.go |
| DBLogSql | func | 单测在用 | 0 | 0 |  | unitTest | pkg\morekit\morekit_storage.go |
| DBResult | type | 单测在用 | 0 | 0 |  | unitTest | internal\kitdb\kitdb.go |
| DBUpVersion | func | 单测在用 | 0 | 0 |  | unitTest | pkg\morekit\morekit_version.go |
| DeviceGetBIOSUUID | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_device.go |
| DeviceGetBootTime | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_device.go |
| DeviceGetCPUCores | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_device.go |
| DeviceGetCPUName | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_device.go |
| DeviceGetDefaultIP | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_device.go |
| DeviceGetDiskTotalGB | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_device.go |
| DeviceGetInfo | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_device.go |
| DeviceGetIPList | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_device.go |
| DeviceGetMACList | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_device.go |
| DeviceGetMemoryGB | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_device.go |
| DeviceGetName | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_device.go |
| EditCategoryData | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitrepository\category.go |
| EditSysLog | method | 单测在用 | 0 | 0 |  | unitTest | pkg\morekit\morekit_service_sys_log.go |
| EncAesCbcDecrypt | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncAesCbcEncrypt | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncArgon2idHash | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncArgon2idVerify | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncBase64Decode | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncBase64Encode | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncBase64URLDecode | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncBase64URLEncode | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncBcryptHash | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncBcryptVerify | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncDesDecrypt | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncDesEncrypt | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncHmacSha256 | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncHmacSha512 | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncMd5 | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncRsaDecrypt | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncRsaEncrypt | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncRsaGenerateKey | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncRsaSign | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncRsaVerify | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncSha1 | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncSha256 | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncSha512 | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncUrlDecode | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncUrlEncode | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EnsureRoleMenuGrants | func | 单测在用 | 0 | 0 |  | unitTest | pkg\morekit\morekit_service_sys_role_permis.go |
| FileConfig | type | 单测在用 | 0 | 0 |  | cmd,unitTest | internal\kitfile\kitfile.go |
| FileCopy | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_file.go |
| FileRead | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_file.go |
| FileReadLarge | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_file.go |
| FileUploadWithConfig | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_file.go |
| FileWrite | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_file.go |
| FolderClear | func | 单测在用 | 0 | 0 |  | cmd,unitTest | pkg\morekit\morekit_file.go |
| Frame | type | 单测在用 | 0 | 0 |  | unitTest | internal\kitllm\kitllm.go |
| GetCategoryDataList | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitrepository\category.go |
| GetDeviceId | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitdevice\kitdevice.go |
| GetDeviceInfo | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitdevice\kitdevice.go |
| GetDeviceName | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitdevice\kitdevice.go |
| GetFreePort | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitnetwork\kitnetwork.go |
| GetIPList | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitdevice\kitdevice.go |
| GetMACList | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitdevice\kitdevice.go |
| GoInstallCandidates | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitlang\kitlang_go.go |
| IgnoreRootsUser | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitrepository\sys_user.go |
| IsFolderExist | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitfile\kitfile.go |
| IsTextFile | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitfile\kitfile_probe.go |
| LoadOrEmpty | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitsnapshot\kitsnapshot.go |
| LoadTpl | func | 单测在用 | 0 | 0 |  | unitTest | internal\kittemplate\kittemplate.go |
| MapperInner | type | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitmapper_test.go |
| NetworkGetFreePort | func | 单测在用 | 0 | 0 |  | unitTest | pkg\morekit\morekit_facade.go |
| NetworkIsPortActivate | func | 单测在用 | 0 | 0 |  | unitTest | pkg\morekit\morekit_facade.go |
| ParseProject | func | 单测在用 | 0 | 0 |  | unitTest | internal\kittextedit\kittextedit_project.go |
| PruneApprovalMenus | func | 单测在用 | 0 | 0 |  | unitTest | pkg\morekit\morekit_seed.go |
| RemoveCategoryData | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitrepository\category.go |
| RsaDecrypt | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitencryption\kitencryption.go |
| RsaEncrypt | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitencryption\kitencryption.go |
| RsaGenerateKey | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitencryption\kitencryption.go |
| RsaSign | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitencryption\kitencryption.go |
| RsaVerify | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitencryption\kitencryption.go |
| SafeFileName | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitfile\kitfile.go |
| SeedApprovalMenus | func | 单测在用 | 0 | 0 |  | unitTest | pkg\morekit\morekit_seed.go |
| SetCategoryColumns | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitrepository\category.go |
| SetCurrentUserInfo | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitrepository\crud.go |
| SetManagerLogger | func | 单测在用 | 0 | 0 |  | unitTest | pkg\morekit\morekit_manager.go |
| SnapshotInitOnce | func | 单测在用 | 0 | 0 |  | unitTest | pkg\morekit\morekit_storage.go |
| SQLForTable | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitschema\kitschema.go |
| SysActionRepo | func | 单测在用 | 0 | 0 |  | cmd,unitTest | internal\kitrepository\sys_action.go |
| SysCategoryRepo | func | 单测在用 | 0 | 0 |  | cmd,unitTest | internal\kitrepository\sys_category.go |
| SysDictRepo | func | 单测在用 | 0 | 0 |  | cmd,unitTest | internal\kitrepository\sys_dict.go |
| SysLogRepo | func | 单测在用 | 0 | 0 |  | cmd,unitTest | internal\kitrepository\sys_log.go |
| SysOrgRepo | func | 单测在用 | 0 | 0 |  | cmd,unitTest | internal\kitrepository\sys_org.go |
| SysRolePermisRepo | func | 单测在用 | 0 | 0 |  | cmd,unitTest | internal\kitrepository\sys_role_permis.go |
| SysRoleRepo | func | 单测在用 | 0 | 0 |  | cmd,unitTest | internal\kitrepository\sys_role.go |
| SysUserOrgRoleEnrichInfo | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitrepository\sys_user_org_role.go |
| SysUserOrgRoleRepo | func | 单测在用 | 0 | 0 |  | cmd,unitTest | internal\kitrepository\sys_user_org_role.go |
| SysUserRepo | func | 单测在用 | 0 | 0 |  | cmd,unitTest | internal\kitrepository\sys_user.go |
| TestAddCategoryDataKeepsCallerMap | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\category_data_test.go |
| TestAddNodeRejectsMismatchedApproverType | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\approval_node_rule_test.go |
| TestAddNodeRejectsUnknownFlow | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\approval_node_rule_test.go |
| TestAddSysActionRejectsBitOverflow | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\log_action_test.go |
| TestAddSysActionRejectsBlank | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_sys_test.go |
| TestAddSysCategoryRejectsBlank | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_approval_test.go |
| TestAddSysDictTrimsKey | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_sys_test.go |
| TestAddSysLogClipsTitle | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\log_action_test.go |
| TestAddSysLogRejectsExternalWriter | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\log_action_test.go |
| TestAddSysOrgRejectsBlank | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_approval_test.go |
| TestAddSysRolePermisRejectsDuplicate | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\iam_test.go |
| TestAddSysRoleSortOrderAppends | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_role_test.go |
| TestAddSysUserRejectsBlankAccount | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_user_test.go |
| TestAddSysUserRejectsDuplicateAccount | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_user_test.go |
| TestAddSysUserTrimsAccount | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_user_test.go |
| TestAppDataPath | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\template_test.go |
| TestAppDataPathIsAbsolute | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\app_data_test.go |
| TestAppDataPathRejectsSeparator | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\app_data_test.go |
| TestApprovalFlowBlockedWhenSwitchOff | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\approval_node_rule_test.go |
| TestApprovalFlowRejectEndsInstance | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\approval_node_rule_test.go |
| TestApprovalFlowSubmitApprovePass | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\approval_node_rule_test.go |
| TestApprovalFlowWithdrawPermission | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\approval_node_rule_test.go |
| TestAuthzPassWithMatchedPermis | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_role_test.go |
| TestAuthzPassWithSystemContext | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_role_test.go |
| TestAuthzRejectMissingPermis | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_role_test.go |
| TestAuthzRejectRequireRootForNormalUser | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_role_test.go |
| TestAuthzRejectSeedWithoutIdentity | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_role_test.go |
| TestAuthzRejectWithoutIdentity | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_role_test.go |
| TestBatchAddSysUserOrgRoleSkipsDuplicates | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_user_test.go |
| TestBatchRemoveSysOrgChecksChildrenOnce | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_sys_test.go |
| TestBatchRemoveSysRoleKeepsArgIntact | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_role_test.go |
| TestBatchRemoveSysUserKeepsArgIntact | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_user_test.go |
| TestBatchRemoveSysUserRejectsMissing | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_user_test.go |
| TestBindUserOrgRolesReplacesAndDedupes | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_user_test.go |
| TestBootstrapValidatesRequiredFields | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\query_shadow_test.go |
| TestBuildFileName | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestBuildWhere | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\mapper_test.go |
| TestCategoryAddCaseInsensitiveReserved | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\category_data_test.go |
| TestCategoryImportRoundTripExport | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\category_data_test.go |
| TestCategoryPageOrderStable | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\category_data_test.go |
| TestClearByUserRemovesAll | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_user_test.go |
| TestCompareVersion | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\template_test.go |
| TestCompareVersionToleratesPrefixAndSuffix | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\app_data_test.go |
| TestDateFormatDay | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\avatar_test.go |
| TestDBColumnTypeByValue | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitdb_test.go |
| TestDBEnsureSchemaVersionRejectsMismatch | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\db_test.go |
| TestDBEnsureSchemaVersionStampsEmptyDB | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\db_test.go |
| TestDBExecAll | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\db_test.go |
| TestDBExecSQL | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\db_test.go |
| TestDBInitSchema | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\db_test.go |
| TestDBLogSql | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\db_test.go |
| TestDBUpVersionRejectsEmpty | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\query_shadow_test.go |
| TestDecodeText | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encoding_test.go |
| TestDecodeTextUTF16BOM | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encoding_test.go |
| TestDecodeTextUTF16OddBytes | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encoding_test.go |
| TestDeviceGetBIOSUUID | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| TestDeviceGetBootTime | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| TestDeviceGetCPUCores | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| TestDeviceGetCPUName | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| TestDeviceGetDefaultIP | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| TestDeviceGetDiskTotalGB | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| TestDeviceGetId | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| TestDeviceGetInfo | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| TestDeviceGetIPList | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| TestDeviceGetMACList | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| TestDeviceGetMemoryGB | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| TestDeviceGetName | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| TestDirExists | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestEditBizApprovalFlowNodeKeepsKeys | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_approval_test.go |
| TestEditBizApprovalKeepsKeys | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_approval_test.go |
| TestEditBizApprovalRecordKeepsKeys | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_approval_test.go |
| TestEditBizApprovalTaskKeepsKeys | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_approval_test.go |
| TestEditCategoryDataIgnoresReservedColumns | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\category_data_test.go |
| TestEditCategoryDataMissingRow | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\category_data_test.go |
| TestEditCategoryDataRejectsDeletedRow | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\category_data_test.go |
| TestEditNodeClearsStaleSideIds | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\approval_node_rule_test.go |
| TestEditNodeRejectsApproveWithoutApprover | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\approval_node_rule_test.go |
| TestEditSysActionRejectsBadBit | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\log_action_test.go |
| TestEditSysActionRejectsBitConflict | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_sys_test.go |
| TestEditSysCategoryBreaksOnDirtyRing | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_sys_test.go |
| TestEditSysCategoryRejectsDanglingParent | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_sys_test.go |
| TestEditSysDictReserveKey | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_sys_test.go |
| TestEditSysLogClipsTitle | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\log_action_test.go |
| TestEditSysLogKeepsUnsetFields | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_approval_test.go |
| TestEditSysOrgKeepsTrimmed | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_approval_test.go |
| TestEditSysOrgRejectsCycle | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_sys_test.go |
| TestEditSysOrgRejectsDanglingParent | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_sys_test.go |
| TestEditSysRoleKeepsRootCode | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_approval_test.go |
| TestEditSysRolePermisKeepsUnsetFields | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_role_test.go |
| TestEditSysUserAcceptsOwnAccount | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\iam_test.go |
| TestEditSysUserKeepsRootAccountType | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_user_test.go |
| TestEditSysUserKeepsUnsetFields | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_user_test.go |
| TestEditSysUserOrgRoleKeepsUnsetFields | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_user_test.go |
| TestEditSysUserRejectsDuplicatedAccount | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\iam_test.go |
| TestEncAesCbc | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| TestEncAesGcm | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| TestEncArgon2id | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| TestEncArgon2idRejectsOversizedParams | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| TestEncBase64 | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| TestEncBase64URL | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| TestEncBcrypt | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| TestEncBcryptLongPassword | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| TestEncDes | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| TestEncHmacSha256 | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| TestEncHmacSha512 | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| TestEncMd5 | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| TestEncodeGBK | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encoding_test.go |
| TestEncRsa | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| TestEncSha1 | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| TestEncSha256 | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| TestEncSha512 | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| TestEncUrl | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| TestEnsureRoleMenuGrantsIdempotent | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_role_test.go |
| TestErrDBUnavailableExported | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\global_service_test.go |
| TestExcelBuildSingleSheet | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\export_test.go |
| TestExpandEnvPath | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\app_data_test.go |
| TestExportAndSaveAtomic | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\export_test.go |
| TestExportEmptyRowsAndSave | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\export_test.go |
| TestExportFourFormats | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\export_test.go |
| TestFileAtomicAndProbe | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestFileCopy | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestFileRead | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestFileReadLarge | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestFileReadProjectTextFile | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestFileUpload | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestFileWrite | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestFolderClear | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestFolderCopy | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestGetAvatar | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\avatar_test.go |
| TestGetCategoryDataPageSizeCapped | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\category_data_test.go |
| TestGetDescendantOrgIdsEmptyRoot | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_approval_test.go |
| TestGetSysActionGroupedEmptyIsArray | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_sys_test.go |
| TestGetSysCategoryListByTypeRejectsZero | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\global_service_test.go |
| TestGetSysDictValueRejectsEmptyKey | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\global_service_test.go |
| TestGetSysUserDtoMapByIdsEmpty | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\global_service_test.go |
| TestGetUserOrgListStableOrder | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\iam_test.go |
| TestGobRead | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestGobWrite | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestIsTextFileCoversDocsAndDotfiles | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestJsonRead | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestJsonWrite | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestKitDBRejectsBadPath | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitdb_test.go |
| TestKitDBSQLitePragmas | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitdb_test.go |
| TestKitDBTransactMetaSingleConn | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitdb_test.go |
| TestKitDBTransactRollback | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitdb_test.go |
| TestKitDeviceIDStable | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kit_device_lang_test.go |
| TestKitDeviceListNoDup | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kit_device_lang_test.go |
| TestKitEncryptionArgon2RejectsVariant | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encoding_test.go |
| TestKitEncryptionRSAPKCS1Pub | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encoding_test.go |
| TestKitEncryptionRSASignPKCS8 | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encoding_test.go |
| TestKitLangGoInstallCandidates | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kit_device_lang_test.go |
| TestKitLangGoInstallCandidatesX86 | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kit_device_lang_test.go |
| TestKitLLMChatEmptyStream | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestKitLLMChatFinishWithoutDone | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestKitLLMChatOllamaReasoningFrames | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestKitLLMChatOllamaThink | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestKitLLMChatOptionNumeric | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestKitLLMChatStreamMissingDone | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestKitLLMDeleteModelErrorFrame | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestKitLLMDeleteModelRejectsEmptyName | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestKitLLMListModelsCloudV1Base | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestKitLLMListModelsErrorFrame | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestKitLLMListModelsRejectsEmptyBase | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestKitLLMPullModelErrorChunk | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestKitLLMUnloadErrorFrame | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestKitMapperBatchMatchesSingle | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitmapper_test.go |
| TestKitMapperBatchNilElement | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitmapper_test.go |
| TestKitMapperBatchPtrFallsBack | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitmapper_test.go |
| TestKitMapperMatchesCopier | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitmapper_test.go |
| TestKitMapperSingleNilPointer | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitmapper_test.go |
| TestKitRepositoryAddRejectsIncompleteBase | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_test.go |
| TestKitRepositoryBatchRemoveChunk | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_test.go |
| TestKitRepositoryBatchRemoveEmptyID | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_test.go |
| TestKitRepositoryBizApproval | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_biz_test.go |
| TestKitRepositoryBizApprovalFlow | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_biz_test.go |
| TestKitRepositoryBizApprovalFlowNode | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_biz_test.go |
| TestKitRepositoryBizApprovalRecord | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_biz_test.go |
| TestKitRepositoryBizApprovalTask | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_biz_test.go |
| TestKitRepositoryEnrichKeepsPartial | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_test.go |
| TestKitRepositoryGetPageBeyondLast | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_test.go |
| TestKitRepositoryGetPageSizeCap | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_test.go |
| TestKitRepositoryGetPageSmallSize | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_test.go |
| TestKitRepositoryMapperParity | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitmapper_test.go |
| TestKitRepositoryOrderBy | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_test.go |
| TestKitRepositoryRejectsIllegalKeywordColumn | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_test.go |
| TestKitRepositoryScanRowsIndependent | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_test.go |
| TestKitRepositorySysAction | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\repository_service_test.go |
| TestKitRepositorySysCategory | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\repository_service_test.go |
| TestKitRepositorySysDict | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\repository_service_test.go |
| TestKitRepositorySysLog | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\repository_service_test.go |
| TestKitRepositorySysOrg | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\repository_service_test.go |
| TestKitRepositorySysRole | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\repository_service_test.go |
| TestKitRepositorySysRolePermis | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\repository_service_test.go |
| TestKitRepositorySysUser | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\repository_service_test.go |
| TestKitRepositorySysUserOrgRole | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\repository_service_test.go |
| TestKitRepositoryWhereCore | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_test.go |
| TestKitRepositoryWhereLogKeyword | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_test.go |
| TestKitRepositoryWhereUser | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_test.go |
| TestKitSchemaScopeFilter | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitschema_test.go |
| TestKitSchemaStatementsWellFormed | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitschema_test.go |
| TestKitSchemaTables | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitschema_test.go |
| TestKitTemplateCreateDir | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kittext_template_test.go |
| TestKitTemplateEmptyPath | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kittext_template_test.go |
| TestKitTemplateKeepOldFile | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kittext_template_test.go |
| TestKitTextEditAppendEmptyFile | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kittext_template_test.go |
| TestKitTextEditAppendInnerMatch | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kittext_template_test.go |
| TestKitTextEditApplyProjectTwoPhase | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kittext_template_test.go |
| TestKitTextEditParseProjectForms | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kittext_template_test.go |
| TestKitTextEditParseProjectRejectsDuplicate | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kittext_template_test.go |
| TestKitYamlDurationBadNode | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitschema_test.go |
| TestKitYamlDurationBadString | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitschema_test.go |
| TestKitYamlDurationNull | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitschema_test.go |
| TestKitYamlDurationParse | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitschema_test.go |
| TestLangFindGoCommandDefault | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encoding_test.go |
| TestLangFindGoCommandGOROOT | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encoding_test.go |
| TestLangFindGoCommandNotFound | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encoding_test.go |
| TestLangFindGoCommandPATH | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encoding_test.go |
| TestLLMChatEstimatesUsage | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestLLMChatOllama | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestLLMChatOpenAI | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestLLMChatOpenAIDisableThinking | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestLLMChatOpenAIReasoningContent | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestLLMChatStreamRejectsFormatWithTools | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestLLMChatStreamToolCalls | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestLLMFrameFields | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestLLMOnlineModelsJSONContract | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestLLMResolverRejectsDuplicateRole | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestLLMResolverRequiresConfiguredRole | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitllm_test.go |
| TestLoadApprovalSwitchKeepsShare | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\approval_node_rule_test.go |
| TestLoginTrimsAccountNo | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_user_test.go |
| TestLogPersistFailureIsLogged | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\global_service_test.go |
| TestLogTruncatesExplicitTitle | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\db_test.go |
| TestLogWithoutDBAndLogger | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\db_test.go |
| TestLogWritesThroughInternalPath | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\log_action_test.go |
| TestMapperBatch | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\mapper_test.go |
| TestMapperSingle | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\mapper_test.go |
| TestMB | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\app_data_test.go |
| TestNetworkGetFreePort | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\export_test.go |
| TestNetworkIsPortActivate | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\export_test.go |
| TestNetworkPortGuards | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\export_test.go |
| TestPathAndDirExists | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\app_data_test.go |
| TestPathExists | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestProcessStart | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| TestPruneApprovalMenusRemovesRows | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\approval_node_rule_test.go |
| TestQueryShadowCurrentUserInfo | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\query_shadow_test.go |
| TestQueryShadowLogOperatorInfo | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\query_shadow_test.go |
| TestQueryShadowUnmarshalAndMap | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\query_shadow_test.go |
| TestQueryShadowUserAndRole | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\query_shadow_test.go |
| TestReadGatesDegradeAndReject | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_role_test.go |
| TestReadProjectTextFileUnlimited | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestRemoveCategoryDataAffectsRow | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\category_data_test.go |
| TestRemoveCategoryDataDedupIDs | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\category_data_test.go |
| TestRemoveCategoryDataScopedByWorkspace | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\category_data_test.go |
| TestRemoveSysActionClearsPermis | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_role_test.go |
| TestRemoveSysCategoryClearsRolePermis | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_sys_test.go |
| TestRemoveSysDictReserve | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_sys_test.go |
| TestRemoveSysOrgClearsUserBinds | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_sys_test.go |
| TestRemoveSysRoleClearsAssets | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_role_test.go |
| TestRemoveSysRoleProtectsByRoleCode | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_role_test.go |
| TestRemoveSysUserClearsBinds | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_user_test.go |
| TestRemoveSysUserProtectsRootByAccountType | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_approval_test.go |
| TestRepository | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\mapper_test.go |
| TestRepositoryRejectsNilDB | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\db_test.go |
| TestRepositorySetLoggerNil | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\query_shadow_test.go |
| TestResetTablesMultiTableNoFalseDone | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\query_shadow_test.go |
| TestResetTablesRejectsBadName | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\query_shadow_test.go |
| TestResetTablesRollsBack | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\query_shadow_test.go |
| TestResolveApproversHonorsApproverType | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_biz_test.go |
| TestResolveApproversMixedType | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_biz_test.go |
| TestResolveApproversOrgQueryErrorSurfaces | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitrepository_biz_test.go |
| TestRsaDecryptAcceptsPKCS8 | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\encryption_test.go |
| TestSafeFileName | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestSafeFileNameClipsLongName | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestSafeFileNameReserved | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestSafeFileNameStripsControlChars | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestSaveFlowRejectsMixedNodeWithoutBothSides | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\approval_node_rule_test.go |
| TestSnapshotInitOnceJSON | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\db_test.go |
| TestSnapshotPostgresPlaceholder | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\app_data_test.go |
| TestSnapshotSQLiteStore | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\device_test.go |
| TestSource | type | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\mapper_test.go |
| TestSQLiteRejectsBadDBName | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\kitdb_test.go |
| TestSqlQuoteNil | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\app_data_test.go |
| TestSyncCurrentUserInfoRejectsMissingUser | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_sys_test.go |
| TestSysLogRemoveRespectsRetainWindow | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\log_action_test.go |
| TestSystemContextIgnoresGlobalSnapshot | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_role_test.go |
| TestTarget | type | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\mapper_test.go |
| TestTextEditApply | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\template_test.go |
| TestTextEditParse | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\template_test.go |
| TestTextEditValidateAtPath | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\template_test.go |
| TestTplLoad | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\template_test.go |
| TestUniqueNonEmpty | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\dedupe_test.go |
| TestUnitPgsql | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\db_test.go |
| TestUnitSqliteEnc | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\db_test.go |
| TestUnitSqlitePlain | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\db_test.go |
| TestUpAvatarAcceptsNormalSize | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\iam_test.go |
| TestUpAvatarNoTempLeft | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_user_test.go |
| TestUpAvatarRejectExt | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\avatar_test.go |
| TestUpAvatarRejectsOversize | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\iam_test.go |
| TestUpAvatarRejectsTraversal | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\avatar_test.go |
| TestUpAvatarSizeBoundary | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\avatar_test.go |
| TestUpAvatarUnknownUserNoFile | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\avatar_test.go |
| TestUpAvatarWritesForRealUser | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\avatar_test.go |
| TestUploadFileRejectsEscape | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestUploadSmallFileStreamed | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\file_test.go |
| TestUpPwdKeepsCurrentUserSnapshot | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_role_test.go |
| TestUpPwdRejectsBlankPassword | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\service_user_test.go |
| TestUpPwdRejectsSamePassword | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\iam_test.go |
| TestYAMLDuration | func | 单测在用 | 0 | 0 |  | unitTest | pkg\unitTest\yaml_test.go |
| TextEdit | type | 单测在用 | 0 | 0 |  | unitTest | pkg\morekit\morekit_file.go |
| TextEditApply | func | 单测在用 | 0 | 0 |  | unitTest | pkg\morekit\morekit_file.go |
| TmplConfig | type | 单测在用 | 0 | 0 |  | unitTest | pkg\morekit\morekit_facade.go |
| TplLoad | func | 单测在用 | 0 | 0 |  | unitTest | pkg\morekit\morekit_facade.go |
| Transact | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitdb\kitdb_tx.go |
| UnloadOllamaModel | func | 单测在用 | 0 | 0 |  | unitTest | internal\kitllm\kitllm_loaded.go |
| ValidateProject | func | 单测在用 | 0 | 0 |  | unitTest | internal\kittextedit\kittextedit_project.go |
| VersionCompare | func | 单测在用 | 0 | 0 |  | unitTest | pkg\morekit\morekit_facade.go |
| AesCbcDecrypt | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| AesCbcEncrypt | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| AesGcmDecrypt | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| AesGcmEncrypt | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| ApprovalFlagOn | func | 零引用 | 0 | 0 |  |  | pkg\morekit\morekit_approval_switch.go |
| Arg | method | 零引用 | 0 | 0 |  |  | internal\kitrepository\kitrepository.go |
| AssetHandler | func | 零引用 | 0 | 0 |  |  | shell\asset.go |
| Base64Decode | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| Base64Encode | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| Base64URLDecode | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| Base64URLEncode | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| BaseIdEntity | type | 零引用 | 0 | 0 |  |  | internal\kitutility\kitutility.go |
| BasePageEntity | type | 零引用 | 0 | 0 |  |  | internal\kitutility\kitutility.go |
| BcryptVerify | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| BcryptVerifyE | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| BizApprovalEnrichInfo | func | 零引用 | 0 | 0 |  |  | internal\kitrepository\biz_approval.go |
| BizApprovalFlowEnrichInfo | func | 零引用 | 0 | 0 |  |  | internal\kitrepository\biz_approval_flow.go |
| BizApprovalFlowNodeEnrichInfo | func | 零引用 | 0 | 0 |  |  | internal\kitrepository\biz_approval_flow_node.go |
| BizApprovalRecordEnrichInfo | func | 零引用 | 0 | 0 |  |  | internal\kitrepository\biz_approval_record.go |
| BizApprovalTaskEnrichInfo | func | 零引用 | 0 | 0 |  |  | internal\kitrepository\biz_approval_task.go |
| BodyLimit | func | 零引用 | 0 | 0 |  |  | http\engine.go |
| BootstrapResult | type | 零引用 | 0 | 0 |  |  | pkg\morekit\morekit_bootstrap.go |
| BuildCORS | func | 零引用 | 0 | 0 |  |  | http\cors.go |
| ChatResult | type | 零引用 | 0 | 0 |  |  | internal\kitllm\kitllm.go |
| Checkpoint | func | 零引用 | 0 | 0 |  |  | internal\kitdb\sqlite.go |
| CleanSysUserPwd | func | 零引用 | 0 | 0 |  |  | internal\kitrepository\sys_user.go |
| ClearFolder | func | 零引用 | 0 | 0 |  |  | internal\kitfile\kitfile.go |
| ColumnTypeOfMeta | func | 零引用 | 0 | 0 |  |  | internal\kitdb\kitdb.go |
| ColumnTypeOfValue | func | 零引用 | 0 | 0 |  |  | internal\kitdb\kitdb.go |
| ContainsPlaceholder | func | 零引用 | 0 | 0 |  |  | internal\kittextedit\kittextedit.go |
| CopyFile | func | 零引用 | 0 | 0 |  |  | internal\kitfile\kitfile.go |
| CopyFileBuffered | func | 零引用 | 0 | 0 |  |  | internal\kitfile\kitfile.go |
| CopyFolder | func | 零引用 | 0 | 0 |  |  | internal\kitfile\kitfile.go |
| CurrentOperatorID | func | 零引用 | 0 | 0 |  |  | internal\kitrepository\crud.go |
| DBInitSchema | func | 零引用 | 0 | 0 |  |  | pkg\morekit\morekit_schema.go |
| DesDecrypt | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| DesEncrypt | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| EncMachineKeyHex | func | 零引用 | 0 | 0 |  |  | pkg\morekit\morekit_encryption.go |
| FileEdits | type | 零引用 | 0 | 0 |  |  | internal\kittextedit\kittextedit_project.go |
| FindGoCommand | func | 零引用 | 0 | 0 |  |  | internal\kitlang\kitlang.go |
| FunctionCall | type | 零引用 | 0 | 0 |  |  | internal\kitllm\kitllm.go |
| GetBIOSUUID | func | 零引用 | 0 | 0 |  |  | internal\kitdevice\kitdevice.go |
| GetBootTime | func | 零引用 | 0 | 0 |  |  | internal\kitdevice\kitdevice.go |
| GetCPUCores | func | 零引用 | 0 | 0 |  |  | internal\kitdevice\kitdevice.go |
| GetCPUName | func | 零引用 | 0 | 0 |  |  | internal\kitdevice\kitdevice.go |
| GetDefaultIP | func | 零引用 | 0 | 0 |  |  | internal\kitdevice\kitdevice.go |
| GetDiskTotalGB | func | 零引用 | 0 | 0 |  |  | internal\kitdevice\kitdevice.go |
| GetMemoryGB | func | 零引用 | 0 | 0 |  |  | internal\kitdevice\kitdevice.go |
| HmacSha256Str | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| HmacSha512Str | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| IBizApprovalFlowNodeRepo | type | 零引用 | 0 | 0 |  |  | internal\kitrepository\biz_approval_flow_node.go |
| IBizApprovalFlowRepo | type | 零引用 | 0 | 0 |  |  | internal\kitrepository\biz_approval_flow.go |
| IBizApprovalRecordRepo | type | 零引用 | 0 | 0 |  |  | internal\kitrepository\biz_approval_record.go |
| IBizApprovalRepo | type | 零引用 | 0 | 0 |  |  | internal\kitrepository\biz_approval.go |
| IBizApprovalTaskRepo | type | 零引用 | 0 | 0 |  |  | internal\kitrepository\biz_approval_task.go |
| IgnoreRootsRole | func | 零引用 | 0 | 0 |  |  | internal\kitrepository\sys_role.go |
| ImportCategoryData | func | 零引用 | 0 | 0 |  |  | internal\kitrepository\category.go |
| InAny | method | 零引用 | 0 | 0 |  |  | internal\kitrepository\kitrepository.go |
| InitOnce | func | 零引用 | 0 | 0 |  |  | internal\kitsnapshot\kitsnapshot.go |
| Ints | method | 零引用 | 0 | 0 |  |  | internal\kitrepository\kitrepository.go |
| InvalidatePermisDict | func | 零引用 | 0 | 0 |  |  | pkg\morekit\morekit_service_sys_role_permis.go |
| IsLegacyKey | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| IsPortActivate | func | 零引用 | 0 | 0 |  |  | internal\kitnetwork\kitnetwork.go |
| IsSystemContext | func | 零引用 | 0 | 0 |  |  | internal\kitrepository\crud.go |
| ISysActionRepo | type | 零引用 | 0 | 0 |  |  | internal\kitrepository\sys_action.go |
| ISysCategoryRepo | type | 零引用 | 0 | 0 |  |  | internal\kitrepository\sys_category.go |
| ISysDictRepo | type | 零引用 | 0 | 0 |  |  | internal\kitrepository\sys_dict.go |
| ISysLogRepo | type | 零引用 | 0 | 0 |  |  | internal\kitrepository\sys_log.go |
| ISysOrgRepo | type | 零引用 | 0 | 0 |  |  | internal\kitrepository\sys_org.go |
| ISysRolePermisRepo | type | 零引用 | 0 | 0 |  |  | internal\kitrepository\sys_role_permis.go |
| ISysRoleRepo | type | 零引用 | 0 | 0 |  |  | internal\kitrepository\sys_role.go |
| ISysUserOrgRoleRepo | type | 零引用 | 0 | 0 |  |  | internal\kitrepository\sys_user_org_role.go |
| ISysUserRepo | type | 零引用 | 0 | 0 |  |  | internal\kitrepository\sys_user.go |
| LangGoInstallCandidates | func | 零引用 | 0 | 0 |  |  | pkg\morekit\morekit_file.go |
| ListLoadedOllamaModels | func | 零引用 | 0 | 0 |  |  | internal\kitllm\kitllm_loaded.go |
| LogSql | func | 零引用 | 0 | 0 |  |  | internal\kitdb\kitdb.go |
| MachineKey | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| MachineKeyHex | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| Md5Str | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| NewFile | func | 零引用 | 0 | 0 |  |  | internal\kitexcel\kitexcel.go |
| NewResolver | func | 零引用 | 0 | 0 |  |  | internal\kitllm\kitllm_resolver.go |
| NewSQLiteStore | func | 零引用 | 0 | 0 |  |  | internal\kitsnapshot\kitsnapshot_sqlite.go |
| NewWhere | func | 零引用 | 0 | 0 |  |  | internal\kitrepository\kitrepository.go |
| NewWhereFrom | func | 零引用 | 0 | 0 |  |  | internal\kitrepository\kitrepository.go |
| OpenBox | func | 零引用 | 0 | 0 |  |  | shell\shell.go |
| OrLike | method | 零引用 | 0 | 0 |  |  | internal\kitrepository\kitrepository.go |
| Placeholders | func | 零引用 | 0 | 0 |  |  | internal\kitdb\kitdb.go |
| PullProgress | type | 零引用 | 0 | 0 |  |  | internal\kitllm\kitllm.go |
| QueryAuditShadow | type | 零引用 | 0 | 0 |  |  | internal\kitutility\kitutility.go |
| ReadLargeFile | func | 零引用 | 0 | 0 |  |  | internal\kitfile\kitfile.go |
| ReadProjectTextFile | func | 零引用 | 0 | 0 |  |  | internal\kitfile\kitfile_safe.go |
| ReloadFeatureFlags | func | 零引用 | 0 | 0 |  |  | pkg\morekit\morekit_manager.go |
| ResolvedModel | type | 零引用 | 0 | 0 |  |  | internal\kitllm\kitllm_resolver.go |
| Resolver | type | 零引用 | 0 | 0 |  |  | internal\kitllm\kitllm_resolver.go |
| SafeAsset | func | 零引用 | 0 | 0 |  |  | http\spa.go |
| ScopeOf | func | 零引用 | 0 | 0 |  |  | internal\kitschema\kitschema.go |
| SetColWidth | func | 零引用 | 0 | 0 |  |  | internal\kitexcel\kitexcel.go |
| SetLogger | func | 零引用 | 0 | 0 |  |  | internal\kitllm\kitllm_install.go |
| SetRow | func | 零引用 | 0 | 0 |  |  | internal\kitexcel\kitexcel.go |
| Sha1Str | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| Sha256Str | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| Sha512Str | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| ShouldFallback | func | 零引用 | 0 | 0 |  |  | shell\asset.go |
| SortedValues | func | 零引用 | 0 | 0 |  |  | internal\kitdb\kitdb.go |
| SPAHandler | func | 零引用 | 0 | 0 |  |  | shell\asset.go |
| SQLiteStore | type | 零引用 | 0 | 0 |  |  | internal\kitsnapshot\kitsnapshot_sqlite.go |
| Statement | type | 零引用 | 0 | 0 |  |  | internal\kitschema\kitschema.go |
| SysLogEnrichInfo | func | 零引用 | 0 | 0 |  |  | internal\kitrepository\sys_log.go |
| TestBuildCORS | func | 零引用 | 0 | 0 |  |  | http\morehttp_test.go |
| TestShouldFallback | func | 零引用 | 0 | 0 |  |  | shell\shell_test.go |
| TestSPAHandler | func | 零引用 | 0 | 0 |  |  | shell\shell_test.go |
| TestSPARoutes | func | 零引用 | 0 | 0 |  |  | http\morehttp_test.go |
| TestStandardServices | func | 零引用 | 0 | 0 |  |  | shell\shell_test.go |
| TestSwitchGate | func | 零引用 | 0 | 0 |  |  | http\morehttp_test.go |
| TextEditFileEdits | type | 零引用 | 0 | 0 |  |  | pkg\morekit\morekit_file.go |
| TokenUsage | type | 零引用 | 0 | 0 |  |  | internal\kitllm\kitllm.go |
| ToolCall | type | 零引用 | 0 | 0 |  |  | internal\kitllm\kitllm.go |
| ToolFunction | type | 零引用 | 0 | 0 |  |  | internal\kitllm\kitllm.go |
| UnmarshalYAML | method | 零引用 | 0 | 0 |  |  | internal\kityaml\kityaml.go |
| UploadResult | type | 零引用 | 0 | 0 |  |  | internal\kitfile\kitfile.go |
| UrlDecode | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| UrlEncode | func | 零引用 | 0 | 0 |  |  | internal\kitencryption\kitencryption.go |
| ValidateAtPath | func | 零引用 | 0 | 0 |  |  | internal\kittextedit\kittextedit_validate.go |
| WriteAtomic | func | 零引用 | 0 | 0 |  |  | internal\kitfile\kitfile_atomic.go |
| WriteBytes | func | 零引用 | 0 | 0 |  |  | internal\kitexcel\kitexcel.go |
| AddBizApprovalFlow | method | 路由在用 | 1 | 1 | gdfkit,more-api | unitTest | pkg\morekit\morekit_service_biz_approval_flow.go |
| AddBizApprovalFlowNode | method | 路由在用 | 1 | 1 | gdfkit,more-api | unitTest | pkg\morekit\morekit_service_biz_approval_flow_node.go |
| AddSysAction | method | 路由在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web | unitTest | pkg\morekit\morekit_service_sys_action.go |
| AddSysCategory | method | 路由在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web | unitTest | pkg\morekit\morekit_service_sys_category.go |
| AddSysDict | method | 路由在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web | unitTest | pkg\morekit\morekit_service_sys_dict.go |
| AddSysOrg | method | 路由在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web | unitTest | pkg\morekit\morekit_service_sys_org.go |
| AddSysRole | method | 路由在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web | unitTest | pkg\morekit\morekit_service_sys_role.go |
| AddSysRolePermis | method | 路由在用 | 1 | 0 | more-api | unitTest | pkg\morekit\morekit_service_sys_role_permis.go |
| AddSysUserOrgRole | method | 路由在用 | 1 | 0 | more-api | unitTest | pkg\morekit\morekit_service_sys_user_org_role.go |
| ApprovalEnabled | func | 路由在用 | 1 | 0 | more-api | unitTest | pkg\morekit\morekit_manager.go |
| BatchRemoveBizApprovalFlow | method | 路由在用 | 1 | 1 | gdfkit,more-api | unitTest | pkg\morekit\morekit_service_biz_approval_flow.go |
| BatchRemoveBizApprovalFlowNode | method | 路由在用 | 1 | 1 | gdfkit,more-api | unitTest | pkg\morekit\morekit_service_biz_approval_flow_node.go |
| BatchRemoveSysAction | method | 路由在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web | unitTest | pkg\morekit\morekit_service_sys_action.go |
| BatchRemoveSysCategory | method | 路由在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web | unitTest | pkg\morekit\morekit_service_sys_category.go |
| BatchRemoveSysDict | method | 路由在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web | unitTest | pkg\morekit\morekit_service_sys_dict.go |
| BatchRemoveSysLog | method | 路由在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web | unitTest | pkg\morekit\morekit_service_sys_log.go |
| BatchRemoveSysOrg | method | 路由在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web | unitTest | pkg\morekit\morekit_service_sys_org.go |
| BatchRemoveSysRole | method | 路由在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web | unitTest | pkg\morekit\morekit_service_sys_role.go |
| BatchRemoveSysRolePermis | method | 路由在用 | 1 | 0 | more-api | unitTest | pkg\morekit\morekit_service_sys_role_permis.go |
| BatchRemoveSysUserOrgRole | method | 路由在用 | 1 | 0 | more-api | unitTest | pkg\morekit\morekit_service_sys_user_org_role.go |
| EditBizApprovalFlow | method | 路由在用 | 1 | 1 | gdfkit,more-api | unitTest | pkg\morekit\morekit_service_biz_approval_flow.go |
| EditBizApprovalFlowNode | method | 路由在用 | 1 | 1 | gdfkit,more-api | unitTest | pkg\morekit\morekit_service_biz_approval_flow_node.go |
| EditSysAction | method | 路由在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool | unitTest | pkg\morekit\morekit_service_sys_action.go |
| EditSysCategory | method | 路由在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool | unitTest | pkg\morekit\morekit_service_sys_category.go |
| EditSysDict | method | 路由在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool | unitTest | pkg\morekit\morekit_service_sys_dict.go |
| EditSysOrg | method | 路由在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool | unitTest | pkg\morekit\morekit_service_sys_org.go |
| EditSysRole | method | 路由在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool | unitTest | pkg\morekit\morekit_service_sys_role.go |
| EditSysRolePermis | method | 路由在用 | 1 | 0 | more-api | unitTest | pkg\morekit\morekit_service_sys_role_permis.go |
| EditSysUserOrgRole | method | 路由在用 | 1 | 0 | more-api | unitTest | pkg\morekit\morekit_service_sys_user_org_role.go |
| EngineConfig | type | 路由在用 | 1 | 0 | more-api |  | http\engine.go |
| Fail | func | 路由在用 | 8 | 2 | gdf_ceip,gdfkit,gdfkit2026-local,more,more-api,more-book,more-coder,more-empty,more-project,more-stocker |  | internal\kitutility\kitutility.go |
| GetBizApprovalCount | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_biz_approval.go |
| GetBizApprovalFlowCount | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_biz_approval_flow.go |
| GetBizApprovalFlowList | method | 路由在用 | 1 | 1 | gdfkit,more-api |  | pkg\morekit\morekit_service_biz_approval_flow.go |
| GetBizApprovalFlowNodeCount | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_biz_approval_flow_node.go |
| GetBizApprovalFlowNodeList | method | 路由在用 | 1 | 4 | gdfkit,more-api,more-daily,more-empty,more-web |  | pkg\morekit\morekit_service_biz_approval_flow_node.go |
| GetBizApprovalFlowNodePage | method | 路由在用 | 1 | 1 | gdfkit,more-api |  | pkg\morekit\morekit_service_biz_approval_flow_node.go |
| GetBizApprovalFlowNodeSingle | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_biz_approval_flow_node.go |
| GetBizApprovalFlowPage | method | 路由在用 | 1 | 3 | gdfkit,more-api,more-daily,more-empty |  | pkg\morekit\morekit_service_biz_approval_flow.go |
| GetBizApprovalFlowSingle | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_biz_approval_flow.go |
| GetBizApprovalList | method | 路由在用 | 2 | 1 | gdfkit,more-api,more-empty |  | pkg\morekit\morekit_service_biz_approval.go |
| GetBizApprovalPage | method | 路由在用 | 1 | 3 | gdfkit,more-api,more-daily,more-empty |  | pkg\morekit\morekit_service_biz_approval.go |
| GetBizApprovalRecordCount | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_biz_approval_record.go |
| GetBizApprovalRecordList | method | 路由在用 | 1 | 1 | gdfkit,more-api |  | pkg\morekit\morekit_service_biz_approval_record.go |
| GetBizApprovalRecordPage | method | 路由在用 | 1 | 3 | gdfkit,more-api,more-daily,more-empty |  | pkg\morekit\morekit_service_biz_approval_record.go |
| GetBizApprovalRecordSingle | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_biz_approval_record.go |
| GetBizApprovalSingle | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_biz_approval.go |
| GetBizApprovalTaskCount | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_biz_approval_task.go |
| GetBizApprovalTaskList | method | 路由在用 | 1 | 1 | gdfkit,more-api |  | pkg\morekit\morekit_service_biz_approval_task.go |
| GetBizApprovalTaskPage | method | 路由在用 | 1 | 1 | gdfkit,more-api |  | pkg\morekit\morekit_service_biz_approval_task.go |
| GetBizApprovalTaskSingle | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_biz_approval_task.go |
| GetSysActionCount | method | 路由在用 | 1 | 1 | more,more-api |  | pkg\morekit\morekit_service_sys_action.go |
| GetSysActionGrouped | method | 路由在用 | 1 | 0 | more-api | unitTest | pkg\morekit\morekit_service_sys_action.go |
| GetSysActionList | method | 路由在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web |  | pkg\morekit\morekit_service_sys_action.go |
| GetSysActionPage | method | 路由在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool |  | pkg\morekit\morekit_service_sys_action.go |
| GetSysActionSingle | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_sys_action.go |
| GetSysCategoryCount | method | 路由在用 | 1 | 1 | more,more-api |  | pkg\morekit\morekit_service_sys_category.go |
| GetSysCategoryList | method | 路由在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web |  | pkg\morekit\morekit_service_sys_category.go |
| GetSysCategoryPage | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_sys_category.go |
| GetSysCategorySingle | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_sys_category.go |
| GetSysDictCount | method | 路由在用 | 1 | 1 | more,more-api |  | pkg\morekit\morekit_service_sys_dict.go |
| GetSysDictList | method | 路由在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web |  | pkg\morekit\morekit_service_sys_dict.go |
| GetSysDictPage | method | 路由在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool |  | pkg\morekit\morekit_service_sys_dict.go |
| GetSysDictSingle | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_sys_dict.go |
| GetSysLogCount | method | 路由在用 | 1 | 1 | more,more-api |  | pkg\morekit\morekit_service_sys_log.go |
| GetSysLogList | method | 路由在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web |  | pkg\morekit\morekit_service_sys_log.go |
| GetSysLogPage | method | 路由在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool | unitTest | pkg\morekit\morekit_service_sys_log.go |
| GetSysLogSingle | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_sys_log.go |
| GetSysOrgCount | method | 路由在用 | 1 | 1 | more,more-api |  | pkg\morekit\morekit_service_sys_org.go |
| GetSysOrgList | method | 路由在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web |  | pkg\morekit\morekit_service_sys_org.go |
| GetSysOrgPage | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_sys_org.go |
| GetSysOrgSingle | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_sys_org.go |
| GetSysRoleCount | method | 路由在用 | 1 | 1 | more,more-api |  | pkg\morekit\morekit_service_sys_role.go |
| GetSysRoleList | method | 路由在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web | unitTest | pkg\morekit\morekit_service_sys_role.go |
| GetSysRolePage | method | 路由在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool |  | pkg\morekit\morekit_service_sys_role.go |
| GetSysRolePermisCount | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_sys_role_permis.go |
| GetSysRolePermisList | method | 路由在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web |  | pkg\morekit\morekit_service_sys_role_permis.go |
| GetSysRolePermisPage | method | 路由在用 | 1 | 0 | more-api | unitTest | pkg\morekit\morekit_service_sys_role_permis.go |
| GetSysRolePermisSingle | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_sys_role_permis.go |
| GetSysRoleSingle | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_sys_role.go |
| GetSysUserOrgRoleCount | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_sys_user_org_role.go |
| GetSysUserOrgRoleList | method | 路由在用 | 1 | 1 | gdfkit,more-api |  | pkg\morekit\morekit_service_sys_user_org_role.go |
| GetSysUserOrgRolePage | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_sys_user_org_role.go |
| GetSysUserOrgRoleSingle | method | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_sys_user_org_role.go |
| Group | method | 路由在用 | 4 | 18 | datakit,gdf_ceip,gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-ui,more-web |  | internal\kitrepository\kitrepository.go |
| Load | method | 路由在用 | 4 | 1 | gdfkit,more,more-api,more-coder,more-daily | unitTest | internal\kitsnapshot\kitsnapshot_sqlite.go |
| ManBizApprovalFlowNodeService | func | 路由在用 | 1 | 0 | more-api | unitTest | pkg\morekit\morekit_service_biz_approval_flow_node.go |
| ManBizApprovalFlowService | func | 路由在用 | 1 | 0 | more-api | unitTest | pkg\morekit\morekit_service_biz_approval_flow.go |
| ManBizApprovalRecordService | func | 路由在用 | 1 | 0 | more-api | unitTest | pkg\morekit\morekit_service_biz_approval_record.go |
| ManBizApprovalService | func | 路由在用 | 2 | 0 | more-api,more-empty | unitTest | pkg\morekit\morekit_service_biz_approval.go |
| ManBizApprovalTaskService | func | 路由在用 | 1 | 0 | more-api | unitTest | pkg\morekit\morekit_service_biz_approval_task.go |
| ManSysActionService | func | 路由在用 | 1 | 1 | more-api,more-daily | unitTest | pkg\morekit\morekit_service_sys_action.go |
| ManSysCategoryService | func | 路由在用 | 1 | 1 | more-api,more-daily | unitTest | pkg\morekit\morekit_service_sys_category.go |
| ManSysDictService | func | 路由在用 | 1 | 1 | more-api,more-daily | unitTest | pkg\morekit\morekit_service_sys_dict.go |
| ManSysLogService | func | 路由在用 | 1 | 1 | more-api,more-daily | unitTest | pkg\morekit\morekit_service_sys_log.go |
| ManSysOrgService | func | 路由在用 | 1 | 1 | more-api,more-daily | unitTest | pkg\morekit\morekit_service_sys_org.go |
| ManSysRolePermisService | func | 路由在用 | 1 | 1 | more-api,more-daily | unitTest | pkg\morekit\morekit_service_sys_role_permis.go |
| ManSysRoleService | func | 路由在用 | 1 | 1 | more-api,more-daily | unitTest | pkg\morekit\morekit_service_sys_role.go |
| ManSysUserOrgRoleService | func | 路由在用 | 1 | 1 | more-api,more-daily | unitTest | pkg\morekit\morekit_service_sys_user_org_role.go |
| NewEngineE | func | 路由在用 | 1 | 0 | more-api |  | http\engine.go |
| NewServer | func | 路由在用 | 2 | 0 | gdfkit,more-api | unitTest | http\serve.go |
| OpenBrowser | func | 路由在用 | 1 | 0 | more-api |  | http\serve.go |
| Options | type | 路由在用 | 17 | 3 | gdf_ceip,gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-web |  | shell\shell.go |
| RemoveBizApprovalFlow | method | 路由在用 | 1 | 3 | gdfkit,more-api,more-daily,more-empty | unitTest | pkg\morekit\morekit_service_biz_approval_flow.go |
| RemoveBizApprovalFlowNode | method | 路由在用 | 1 | 1 | gdfkit,more-api | unitTest | pkg\morekit\morekit_service_biz_approval_flow_node.go |
| RemoveSysAction | method | 路由在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool | unitTest | pkg\morekit\morekit_service_sys_action.go |
| RemoveSysCategory | method | 路由在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool | unitTest | pkg\morekit\morekit_service_sys_category.go |
| RemoveSysDict | method | 路由在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool | unitTest | pkg\morekit\morekit_service_sys_dict.go |
| RemoveSysLog | method | 路由在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool | unitTest | pkg\morekit\morekit_service_sys_log.go |
| RemoveSysOrg | method | 路由在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool | unitTest | pkg\morekit\morekit_service_sys_org.go |
| RemoveSysRole | method | 路由在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool | unitTest | pkg\morekit\morekit_service_sys_role.go |
| RemoveSysRolePermis | method | 路由在用 | 1 | 0 | more-api | unitTest | pkg\morekit\morekit_service_sys_role_permis.go |
| RemoveSysUserOrgRole | method | 路由在用 | 1 | 0 | more-api | unitTest | pkg\morekit\morekit_service_sys_user_org_role.go |
| RequireActionCode | func | 路由在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_sys_role_permis.go |
| Serve | func | 路由在用 | 2 | 0 | gdfkit,more-api |  | http\serve.go |
| SwitchGate | func | 路由在用 | 1 | 0 | more-api |  | http\gate.go |
| AddBizApproval | method | 前端绑定在用 | 0 | 1 | gdfkit | unitTest | pkg\morekit\morekit_service_biz_approval.go |
| AddBizApprovalRecord | method | 前端绑定在用 | 0 | 1 | gdfkit | unitTest | pkg\morekit\morekit_service_biz_approval_record.go |
| AddBizApprovalTask | method | 前端绑定在用 | 0 | 1 | gdfkit | unitTest | pkg\morekit\morekit_service_biz_approval_task.go |
| Apply | func | 前端绑定在用 | 0 | 1 | gdfkit | unitTest | internal\kittextedit\kittextedit_apply.go |
| BatchRemoveBizApproval | method | 前端绑定在用 | 0 | 1 | gdfkit |  | pkg\morekit\morekit_service_biz_approval.go |
| BatchRemoveBizApprovalRecord | method | 前端绑定在用 | 0 | 1 | gdfkit |  | pkg\morekit\morekit_service_biz_approval_record.go |
| BatchRemoveBizApprovalTask | method | 前端绑定在用 | 0 | 1 | gdfkit |  | pkg\morekit\morekit_service_biz_approval_task.go |
| Between | method | 前端绑定在用 | 0 | 1 | gdfkit |  | internal\kitrepository\kitrepository.go |
| BizApprovalFlowNodeQuery | type | 前端绑定在用 | 0 | 2 | gdfkit,more-ui |  | internal\kitrepository\biz_approval_flow_node.go |
| BizApprovalFlowNodeService | type | 前端绑定在用 | 0 | 3 | gdfkit,more-daily,more-empty |  | pkg\morekit\morekit_service_biz_approval_flow_node.go |
| BizApprovalFlowQuery | type | 前端绑定在用 | 0 | 2 | gdfkit,more-ui |  | internal\kitrepository\biz_approval_flow.go |
| BizApprovalFlowService | type | 前端绑定在用 | 0 | 3 | gdfkit,more-daily,more-empty |  | pkg\morekit\morekit_service_biz_approval_flow.go |
| BizApprovalRecordDto | type | 前端绑定在用 | 0 | 2 | gdfkit,more-ui | unitTest | internal\kitrepository\biz_approval_record.go |
| BizApprovalRecordQuery | type | 前端绑定在用 | 0 | 2 | gdfkit,more-ui |  | internal\kitrepository\biz_approval_record.go |
| BizApprovalRecordService | type | 前端绑定在用 | 0 | 3 | gdfkit,more-daily,more-empty |  | pkg\morekit\morekit_service_biz_approval_record.go |
| BizApprovalService | type | 前端绑定在用 | 0 | 3 | gdfkit,more-daily,more-empty |  | pkg\morekit\morekit_service_biz_approval.go |
| BizApprovalTaskDto | type | 前端绑定在用 | 0 | 2 | gdfkit,more-ui | unitTest | internal\kitrepository\biz_approval_task.go |
| BizApprovalTaskService | type | 前端绑定在用 | 0 | 1 | gdfkit |  | pkg\morekit\morekit_service_biz_approval_task.go |
| DBSetLogger | func | 前端绑定在用 | 0 | 1 | more-daily | unitTest | pkg\morekit\morekit_storage.go |
| EditBizApproval | method | 前端绑定在用 | 0 | 1 | gdfkit | unitTest | pkg\morekit\morekit_service_biz_approval.go |
| EditBizApprovalRecord | method | 前端绑定在用 | 0 | 1 | gdfkit | unitTest | pkg\morekit\morekit_service_biz_approval_record.go |
| EditBizApprovalTask | method | 前端绑定在用 | 0 | 1 | gdfkit | unitTest | pkg\morekit\morekit_service_biz_approval_task.go |
| Eq | method | 前端绑定在用 | 0 | 12 | more,more-artint,more-book,more-business,more-coder,more-confucianism,more-education,more-language,more-project,more-resource,more-stocker,more-tool |  | internal\kitrepository\kitrepository.go |
| GetCachePath | method | 前端绑定在用 | 0 | 3 | gdfkit,more,more-stocker |  | pkg\morekit\morekit_global_service.go |
| GetFeatureFlags | method | 前端绑定在用 | 0 | 14 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool |  | pkg\morekit\morekit_global_service.go |
| GetUserOrgList | method | 前端绑定在用 | 0 | 1 | gdfkit | unitTest | pkg\morekit\morekit_service_sys.go |
| GlobalService | type | 前端绑定在用 | 0 | 15 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool |  | pkg\morekit\morekit_global_service.go |
| In | method | 前端绑定在用 | 0 | 18 | gdf_ceip,gdfkit,gdfkit2026-local,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-web |  | internal\kitrepository\kitrepository.go |
| Like | method | 前端绑定在用 | 0 | 1 | gdfkit |  | internal\kitrepository\kitrepository.go |
| OnlineModelsResult | type | 前端绑定在用 | 0 | 1 | more-coder |  | internal\kitllm\kitllm.go |
| PermisItem | type | 前端绑定在用 | 0 | 2 | more,more-ui |  | pkg\morekit\morekit_service_sys_role_permis.go |
| RemoveBizApproval | method | 前端绑定在用 | 0 | 1 | gdfkit |  | pkg\morekit\morekit_service_biz_approval.go |
| RemoveBizApprovalRecord | method | 前端绑定在用 | 0 | 1 | gdfkit |  | pkg\morekit\morekit_service_biz_approval_record.go |
| RemoveBizApprovalTask | method | 前端绑定在用 | 0 | 1 | gdfkit |  | pkg\morekit\morekit_service_biz_approval_task.go |
| Row | type | 前端绑定在用 | 0 | 18 | gdf_ceip,gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-ui,more-web | unitTest | internal\kitdb\kitdb.go |
| SetCachePath | func | 前端绑定在用 | 0 | 1 | more-daily | unitTest | pkg\morekit\morekit_manager.go |
| SetVersion | func | 前端绑定在用 | 0 | 1 | more-daily |  | pkg\morekit\morekit_manager.go |
| Str | method | 前端绑定在用 | 0 | 1 | gdf_ceip |  | internal\kitrepository\kitrepository.go |
| SysActionDto | type | 前端绑定在用 | 0 | 5 | gdfkit,more,more-daily,more-empty,more-ui | unitTest | internal\kitrepository\sys_action.go |
| SysActionQuery | type | 前端绑定在用 | 0 | 4 | gdfkit,more,more-daily,more-ui | unitTest | internal\kitrepository\sys_action.go |
| SysActionService | type | 前端绑定在用 | 0 | 14 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool |  | pkg\morekit\morekit_service_sys_action.go |
| SysCategoryDto | type | 前端绑定在用 | 0 | 6 | gdfkit,more,more-coder,more-daily,more-empty,more-ui | unitTest | internal\kitrepository\sys_category.go |
| SysCategoryQuery | type | 前端绑定在用 | 0 | 14 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-language,more-project,more-resource,more-tool,more-ui | unitTest | internal\kitrepository\sys_category.go |
| SysCategoryService | type | 前端绑定在用 | 0 | 14 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool |  | pkg\morekit\morekit_service_sys_category.go |
| SysDictService | type | 前端绑定在用 | 0 | 14 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool |  | pkg\morekit\morekit_service_sys_dict.go |
| SysLogDto | type | 前端绑定在用 | 0 | 4 | gdfkit,more,more-daily,more-ui | unitTest | internal\kitrepository\sys_log.go |
| SysLogQuery | type | 前端绑定在用 | 0 | 4 | gdfkit,more,more-daily,more-ui | unitTest | internal\kitrepository\sys_log.go |
| SysLogService | type | 前端绑定在用 | 0 | 14 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool |  | pkg\morekit\morekit_service_sys_log.go |
| SysOrgQuery | type | 前端绑定在用 | 0 | 4 | gdfkit,more,more-daily,more-ui |  | internal\kitrepository\sys_org.go |
| SysOrgService | type | 前端绑定在用 | 0 | 14 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool |  | pkg\morekit\morekit_service_sys_org.go |
| SysRolePermisQuery | type | 前端绑定在用 | 0 | 1 | more-ui | unitTest | internal\kitrepository\sys_role_permis.go |
| SysRolePermisService | type | 前端绑定在用 | 0 | 14 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool |  | pkg\morekit\morekit_service_sys_role_permis.go |
| SysRoleQuery | type | 前端绑定在用 | 0 | 4 | gdfkit,more,more-daily,more-ui | unitTest | internal\kitrepository\sys_role.go |
| SysRoleService | type | 前端绑定在用 | 0 | 14 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool |  | pkg\morekit\morekit_service_sys_role.go |
| SysService | type | 前端绑定在用 | 0 | 15 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool |  | pkg\morekit\morekit_service_sys.go |
| SysUserOrgRoleDto | type | 前端绑定在用 | 0 | 4 | gdfkit,more-daily,more-empty,more-ui | unitTest | internal\kitrepository\sys_user_org_role.go |
| SysUserOrgRoleQuery | type | 前端绑定在用 | 0 | 2 | gdfkit,more-ui |  | internal\kitrepository\sys_user_org_role.go |
| SysUserOrgRoleService | type | 前端绑定在用 | 0 | 14 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool |  | pkg\morekit\morekit_service_sys_user_org_role.go |
| SysUserService | type | 前端绑定在用 | 0 | 14 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool |  | pkg\morekit\morekit_service_sys_user.go |
| UploadFile | func | 前端绑定在用 | 0 | 2 | gdf_ceip,more-project |  | internal\kitfile\kitfile.go |
| MapperDemoDst | type | 示例在用 | 0 | 0 |  | cmd | cmd\main_mapper.go |
| MapperDemoSrc | type | 示例在用 | 0 | 0 |  | cmd | cmd\main_mapper.go |
| RepoDemoDto | type | 示例在用 | 0 | 0 |  | cmd | cmd\main_repository.go |
| RepoDemoEntity | type | 示例在用 | 0 | 0 |  | cmd | cmd\main_repository.go |
| Add | method | 宿主Go在用 | 17 | 17 | gdf_ceip,gdfkit,mapkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-web | cmd,unitTest | pkg\morekit\morekit_global_service.go |
| AddSysUser | method | 宿主Go在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web | unitTest | pkg\morekit\morekit_service_sys_user.go |
| APIResult | type | 宿主Go在用 | 16 | 17 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-ui,more-web | unitTest | internal\kitutility\kitutility.go |
| AppDataPath | func | 宿主Go在用 | 3 | 2 | gdfkit,more,more-daily,more-stocker | cmd,unitTest | pkg\morekit\morekit_facade.go |
| ApproveBizApprovalTask | method | 宿主Go在用 | 1 | 3 | more-api,more-daily,more-empty,more-web | unitTest | pkg\morekit\morekit_service_biz_approval.go |
| BaseEntity | type | 宿主Go在用 | 5 | 2 | datakit,gdfkit,more,more-empty,more-project | cmd,unitTest | internal\kitutility\kitutility.go |
| BatchRemove | method | 宿主Go在用 | 3 | 2 | gdf_ceip,gdfkit,more,more-api | cmd,unitTest | internal\kitrepository\kitrepository.go |
| BatchRemoveSysUser | method | 宿主Go在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web | unitTest | pkg\morekit\morekit_service_sys_user.go |
| BindUserOrgRoles | method | 宿主Go在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web | unitTest | pkg\morekit\morekit_service_sys_user_org_role.go |
| BizApproval | type | 宿主Go在用 | 1 | 0 | more-api | cmd,unitTest | internal\kitrepository\biz_approval.go |
| BizApprovalDto | type | 宿主Go在用 | 1 | 2 | gdfkit,more-empty,more-ui | unitTest | internal\kitrepository\biz_approval.go |
| BizApprovalFlow | type | 宿主Go在用 | 1 | 0 | more-api | cmd,unitTest | internal\kitrepository\biz_approval_flow.go |
| BizApprovalFlowDto | type | 宿主Go在用 | 1 | 2 | gdfkit,more-api,more-ui | unitTest | internal\kitrepository\biz_approval_flow.go |
| BizApprovalFlowNode | type | 宿主Go在用 | 1 | 0 | more-api | cmd,unitTest | internal\kitrepository\biz_approval_flow_node.go |
| BizApprovalFlowNodeDto | type | 宿主Go在用 | 1 | 2 | gdfkit,more-api,more-ui | unitTest | internal\kitrepository\biz_approval_flow_node.go |
| BizApprovalQuery | type | 宿主Go在用 | 1 | 2 | gdfkit,more-empty,more-ui |  | internal\kitrepository\biz_approval.go |
| BizApprovalRecord | type | 宿主Go在用 | 1 | 0 | more-api | cmd,unitTest | internal\kitrepository\biz_approval_record.go |
| BizApprovalTask | type | 宿主Go在用 | 1 | 0 | more-api | cmd,unitTest | internal\kitrepository\biz_approval_task.go |
| BizApprovalTaskQuery | type | 宿主Go在用 | 1 | 2 | gdfkit,more-api,more-ui | unitTest | internal\kitrepository\biz_approval_task.go |
| Bootstrap | func | 宿主Go在用 | 16 | 0 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool | unitTest | pkg\morekit\morekit_bootstrap.go |
| BootstrapConfig | type | 宿主Go在用 | 16 | 0 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool | unitTest | pkg\morekit\morekit_bootstrap.go |
| Build | func | 宿主Go在用 | 15 | 3 | gdf_ceip,gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool |  | internal\kitexcel\kitexcel.go |
| BuildFileName | func | 宿主Go在用 | 15 | 1 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool | cmd,unitTest | internal\kitfile\kitfile.go |
| BuildWhere | func | 宿主Go在用 | 5 | 1 | datakit,gdfkit,more,more-empty,more-project | unitTest | internal\kitrepository\kitrepository.go |
| CfgRe | type | 宿主Go在用 | 13 | 1 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-language,more-project,more-resource,more-stocker,more-tool | unitTest | pkg\unitTest\morekit_test.go |
| Chat | func | 宿主Go在用 | 1 | 1 | more | unitTest | internal\kitllm\kitllm_chat.go |
| CheckLatestVersion | method | 宿主Go在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool |  | pkg\morekit\morekit_global_service.go |
| CheckOllama | func | 宿主Go在用 | 1 | 1 | more-coder |  | internal\kitllm\kitllm_install.go |
| ClearByUser | method | 宿主Go在用 | 1 | 0 | more-api | unitTest | pkg\morekit\morekit_service_sys_user_org_role.go |
| Close | method | 宿主Go在用 | 18 | 16 | datakit,gdfkit,mapkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-web | cmd,unitTest | internal\kitdb\pgsql.go |
| ColumnMeta | type | 宿主Go在用 | 2 | 0 | datakit,gdfkit | unitTest | pkg\morekit\morekit_manager.go |
| CompletionOptions | type | 宿主Go在用 | 1 | 1 | more-coder |  | internal\kitllm\kitllm.go |
| ControlWindow | func | 宿主Go在用 | 13 | 0 | more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool |  | shell\box.go |
| DBConfig | type | 宿主Go在用 | 5 | 1 | datakit,gdfkit,more,more-api,more-daily,more-stocker | cmd,unitTest | internal\kitdb\kitdb.go |
| DBCore | func | 宿主Go在用 | 4 | 1 | datakit,gdfkit,more,more-daily,more-stocker | cmd,unitTest | internal\kitdb\kitdb.go |
| DBer | type | 宿主Go在用 | 17 | 1 | datakit,gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool | cmd,unitTest | internal\kitdb\kitdb.go |
| DBExecAll | func | 宿主Go在用 | 14 | 1 | more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool | unitTest | pkg\morekit\morekit_storage.go |
| DBExecSQL | func | 宿主Go在用 | 2 | 1 | more,more-book,more-daily | unitTest | pkg\morekit\morekit_storage.go |
| DBInitBizSchema | func | 宿主Go在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_schema.go |
| DBInitSysSchema | func | 宿主Go在用 | 16 | 0 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool | unitTest | pkg\morekit\morekit_schema.go |
| DBResetTables | func | 宿主Go在用 | 1 | 0 | more-daily | unitTest | pkg\morekit\morekit_schema.go |
| DecodeText | func | 宿主Go在用 | 3 | 0 | datakit,gdfkit,mapkit | unitTest | internal\kitencoding\kitencoding.go |
| DeleteModel | func | 宿主Go在用 | 2 | 2 | more,more-coder | unitTest | internal\kitllm\kitllm_online.go |
| DeviceGetId | func | 宿主Go在用 | 3 | 1 | gdfkit,more,more-daily,more-stocker | cmd,unitTest | pkg\morekit\morekit_device.go |
| DirExists | func | 宿主Go在用 | 1 | 1 | more-daily | cmd,unitTest | internal\kitfile\kitfile.go |
| Duration | type | 宿主Go在用 | 5 | 2 | more,more-api,more-coder,more-daily,more-tool | unitTest | internal\kityaml\kityaml.go |
| Edit | method | 宿主Go在用 | 5 | 16 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-web | cmd,unitTest | pkg\morekit\morekit_global_service.go |
| EditSysUser | method | 宿主Go在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool | unitTest | pkg\morekit\morekit_service_sys_user.go |
| EncAesGcmDecrypt | func | 宿主Go在用 | 4 | 0 | gdfkit,more,more-coder,more-stocker | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncAesGcmEncrypt | func | 宿主Go在用 | 4 | 1 | gdfkit,more,more-coder,more-daily,more-stocker | cmd,unitTest | pkg\morekit\morekit_encryption.go |
| EncodeGBK | func | 宿主Go在用 | 2 | 0 | gdfkit,mapkit | unitTest | internal\kitencoding\kitencoding.go |
| ExcelBuild | func | 宿主Go在用 | 1 | 0 | more | unitTest | pkg\morekit\morekit_facade.go |
| Exec | method | 宿主Go在用 | 12 | 2 | datakit,gdfkit,more,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-language,more-resource,more-stocker,more-tool | cmd,unitTest | internal\kitdb\kitdb_tx.go |
| ExecAll | func | 宿主Go在用 | 1 | 0 | more-stocker | unitTest | internal\kitdb\kitdb_exec.go |
| ExecSQL | func | 宿主Go在用 | 1 | 0 | more-stocker | unitTest | internal\kitdb\kitdb_exec.go |
| Exists | func | 宿主Go在用 | 1 | 1 | more-daily |  | internal\kitfile\kitfile_probe.go |
| ExpandEnvPath | func | 宿主Go在用 | 1 | 0 | more-daily | unitTest | pkg\morekit\morekit_file.go |
| Export | method | 宿主Go在用 | 3 | 17 | gdf_ceip,gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-web | unitTest | pkg\morekit\morekit_export.go |
| ExportAndSave | method | 宿主Go在用 | 2 | 15 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool | unitTest | pkg\morekit\morekit_export.go |
| ExportColumn | type | 宿主Go在用 | 13 | 16 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-ui,more-web | unitTest | internal\kitexport\kitexport.go |
| ExportFormatInfo | type | 宿主Go在用 | 12 | 1 | more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-language,more-project,more-resource,more-stocker,more-tool | unitTest | internal\kitexport\kitexport.go |
| ExportFormats | method | 宿主Go在用 | 3 | 1 | gdfkit,more,more-api | unitTest | pkg\morekit\morekit_export.go |
| ExportRequest | type | 宿主Go在用 | 14 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-ui,more-web | unitTest | internal\kitexport\kitexport.go |
| ExportResult | type | 宿主Go在用 | 13 | 2 | more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-language,more-project,more-resource,more-stocker,more-tool | unitTest | internal\kitexport\kitexport.go |
| ExportService | type | 宿主Go在用 | 1 | 15 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool |  | pkg\morekit\morekit_export.go |
| ExtendWriteDeadline | func | 宿主Go在用 | 1 | 0 | more-api |  | http\serve.go |
| FileExists | func | 宿主Go在用 | 2 | 1 | gdfkit,more-coder | unitTest | pkg\morekit\morekit_file.go |
| FileIsTextFile | func | 宿主Go在用 | 1 | 0 | more-coder | unitTest | pkg\morekit\morekit_file.go |
| FileLogger | func | 宿主Go在用 | 15 | 1 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool |  | internal\kitfile\kitfile.go |
| FileReadProjectTextFile | func | 宿主Go在用 | 1 | 0 | more-coder | unitTest | pkg\morekit\morekit_file.go |
| FileSafeName | func | 宿主Go在用 | 2 | 0 | gdfkit,more | unitTest | pkg\morekit\morekit_file.go |
| FileWriteAtomic | func | 宿主Go在用 | 1 | 0 | more-coder | unitTest | pkg\morekit\morekit_file.go |
| FolderCopy | func | 宿主Go在用 | 1 | 0 | gdfkit | cmd,unitTest | pkg\morekit\morekit_file.go |
| ForRole | method | 宿主Go在用 | 1 | 0 | more-coder | unitTest | internal\kitllm\kitllm_resolver.go |
| GetAvatar | method | 宿主Go在用 | 1 | 16 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-web | unitTest | pkg\morekit\morekit_service_sys.go |
| GetBizApprovalProgress | method | 宿主Go在用 | 1 | 2 | more-api,more-daily,more-empty |  | pkg\morekit\morekit_service_biz_approval.go |
| GetColumns | method | 宿主Go在用 | 1 | 1 | gdfkit |  | pkg\morekit\morekit_global_service.go |
| GetCount | method | 宿主Go在用 | 3 | 1 | datakit,gdfkit,more | cmd,unitTest | internal\kitrepository\kitrepository.go |
| GetCurrentPermis | method | 宿主Go在用 | 1 | 14 | more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web |  | pkg\morekit\morekit_service_sys_role_permis.go |
| GetCurrentUserInfo | func | 宿主Go在用 | 3 | 0 | gdfkit,more,more-empty | unitTest | pkg\morekit\morekit_manager.go |
| GetDescendantOrgIds | func | 宿主Go在用 | 1 | 0 | gdfkit | unitTest | pkg\morekit\morekit_service_sys_org.go |
| GetList | method | 宿主Go在用 | 4 | 1 | datakit,gdfkit,more,more-project | cmd,unitTest | internal\kitrepository\kitrepository.go |
| GetMyApprovalTaskPage | method | 宿主Go在用 | 1 | 2 | more-api,more-daily,more-empty | unitTest | pkg\morekit\morekit_service_biz_approval.go |
| GetOnlineModels | func | 宿主Go在用 | 1 | 1 | more-coder |  | internal\kitllm\kitllm_online.go |
| GetPage | method | 宿主Go在用 | 2 | 1 | gdfkit,more | cmd,unitTest | internal\kitrepository\kitrepository.go |
| GetSingle | method | 宿主Go在用 | 4 | 1 | gdfkit,more,more-empty,more-project | cmd,unitTest | internal\kitrepository\kitrepository.go |
| GetSysCategoryListByType | func | 宿主Go在用 | 1 | 0 | gdfkit | unitTest | pkg\morekit\morekit_sys_helper.go |
| GetSysDictValue | func | 宿主Go在用 | 4 | 0 | gdfkit,more,more-coder,more-stocker | unitTest | pkg\morekit\morekit_sys_helper.go |
| GetSysInfo | method | 宿主Go在用 | 1 | 17 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-ui,more-web |  | pkg\morekit\morekit_global_service.go |
| GetSysRolePermisByRole | method | 宿主Go在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_sys_role_permis.go |
| GetSysUserCount | method | 宿主Go在用 | 1 | 1 | more,more-api |  | pkg\morekit\morekit_service_sys_user.go |
| GetSysUserDtoMapByIds | func | 宿主Go在用 | 1 | 0 | gdfkit | unitTest | pkg\morekit\morekit_sys_helper.go |
| GetSysUserList | method | 宿主Go在用 | 1 | 14 | gdfkit,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web | unitTest | pkg\morekit\morekit_service_sys_user.go |
| GetSysUserOrgRoleByOrg | method | 宿主Go在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_sys_user_org_role.go |
| GetSysUserOrgRoleByRole | method | 宿主Go在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_sys_user_org_role.go |
| GetSysUserOrgRoleByUser | method | 宿主Go在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool |  | pkg\morekit\morekit_service_sys_user_org_role.go |
| GetSysUserPage | method | 宿主Go在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool |  | pkg\morekit\morekit_service_sys_user.go |
| GetSysUserSingle | method | 宿主Go在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_service_sys_user.go |
| GetTableColumns | method | 宿主Go在用 | 3 | 0 | datakit,gdfkit,more | unitTest | internal\kitdb\pgsql.go |
| GetTableNames | method | 宿主Go在用 | 1 | 0 | more | unitTest | internal\kitdb\sqlite.go |
| Import | method | 宿主Go在用 | 2 | 1 | gdfkit,more-coder | unitTest | pkg\morekit\morekit_global_service.go |
| InstallOllama | func | 宿主Go在用 | 2 | 2 | more,more-coder |  | internal\kitllm\kitllm_install.go |
| Int | method | 宿主Go在用 | 2 | 0 | mapkit,more-api | cmd,unitTest | internal\kitrepository\kitrepository.go |
| Int64 | method | 宿主Go在用 | 1 | 0 | more-api | cmd,unitTest | internal\kitrepository\kitrepository.go |
| LangFindGoCommand | func | 宿主Go在用 | 1 | 0 | more-coder | unitTest | pkg\morekit\morekit_file.go |
| ListModels | func | 宿主Go在用 | 1 | 1 | more-coder | unitTest | internal\kitllm\kitllm_list.go |
| LLMChat | func | 宿主Go在用 | 1 | 0 | more-coder | unitTest | pkg\morekit\morekit_llm.go |
| LLMChatStream | func | 宿主Go在用 | 1 | 0 | more-coder | unitTest | pkg\morekit\morekit_llm.go |
| LLMCheckOllama | func | 宿主Go在用 | 1 | 0 | more-coder |  | pkg\morekit\morekit_llm.go |
| LLMDeleteModel | func | 宿主Go在用 | 1 | 0 | more-coder |  | pkg\morekit\morekit_llm.go |
| LLMGetOnlineModels | func | 宿主Go在用 | 1 | 0 | more-coder |  | pkg\morekit\morekit_llm.go |
| LLMInstallOllama | func | 宿主Go在用 | 1 | 0 | more-coder |  | pkg\morekit\morekit_llm.go |
| LLMListLoadedOllamaModels | func | 宿主Go在用 | 1 | 0 | more-coder |  | pkg\morekit\morekit_llm.go |
| LLMListModels | func | 宿主Go在用 | 1 | 0 | more-coder |  | pkg\morekit\morekit_llm.go |
| LLMNewResolver | func | 宿主Go在用 | 1 | 0 | more-coder | unitTest | pkg\morekit\morekit_llm.go |
| LLMPullModel | func | 宿主Go在用 | 1 | 0 | more-coder |  | pkg\morekit\morekit_llm.go |
| LLMSetLogger | func | 宿主Go在用 | 1 | 0 | more-coder |  | pkg\morekit\morekit_llm.go |
| LLMUnloadOllamaModel | func | 宿主Go在用 | 1 | 0 | more-coder |  | pkg\morekit\morekit_llm.go |
| LLMValidateOllamaModel | func | 宿主Go在用 | 1 | 0 | more-coder |  | pkg\morekit\morekit_llm.go |
| LoadApprovalSwitch | func | 宿主Go在用 | 2 | 0 | more-daily,more-empty | unitTest | pkg\morekit\morekit_approval_switch.go |
| Log | func | 宿主Go在用 | 13 | 13 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-language,more-project,more-resource,more-stocker,more-tool | unitTest | pkg\morekit\morekit_global_service.go |
| LoginAsync | method | 宿主Go在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool | unitTest | pkg\morekit\morekit_service_sys.go |
| LogInfo | func | 宿主Go在用 | 2 | 11 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-education,more-language,more-project,more-resource,more-tool |  | pkg\morekit\morekit_global_service.go |
| ManExportService | func | 宿主Go在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_export.go |
| ManGlobalService | func | 宿主Go在用 | 1 | 2 | gdfkit,more-api,more-daily | unitTest | pkg\morekit\morekit_global_service.go |
| ManSysService | func | 宿主Go在用 | 1 | 1 | more-api,more-daily | unitTest | pkg\morekit\morekit_service_sys.go |
| ManSysUserService | func | 宿主Go在用 | 1 | 1 | more-api,more-daily | unitTest | pkg\morekit\morekit_service_sys_user.go |
| MB | func | 宿主Go在用 | 3 | 18 | gdf_ceip,gdfkit2026-local,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-ui,more-web | unitTest | pkg\morekit\morekit_facade.go |
| Message | type | 宿主Go在用 | 16 | 18 | gdf_ceip,gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-ui,more-web | unitTest | internal\kitllm\kitllm.go |
| ModelCapabilities | type | 宿主Go在用 | 1 | 1 | more-coder |  | internal\kitllm\kitllm.go |
| ModelEntry | type | 宿主Go在用 | 1 | 1 | more-coder |  | internal\kitllm\kitllm.go |
| MountDefault | func | 宿主Go在用 | 13 | 0 | more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool |  | shell\box.go |
| NewSQLiteSnapshotStore | func | 宿主Go在用 | 1 | 1 | more-coder,more-daily | unitTest | pkg\morekit\morekit_storage.go |
| Now | func | 宿主Go在用 | 16 | 17 | datakit,gdfkit,gdfkit2026-local,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-web | unitTest | pkg\morekit\morekit_version.go |
| OllamaLoadedModel | type | 宿主Go在用 | 1 | 0 | more-coder |  | internal\kitllm\kitllm.go |
| OllamaStatus | type | 宿主Go在用 | 2 | 1 | more,more-coder |  | internal\kitllm\kitllm.go |
| OpenFilePath | func | 宿主Go在用 | 11 | 0 | more-artint,more-book,more-business,more-coder,more-confucianism,more-education,more-language,more-project,more-resource,more-stocker,more-tool |  | shell\box.go |
| OpenInExplorer | func | 宿主Go在用 | 14 | 14 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-language,more-project,more-resource,more-stocker,more-tool |  | shell\box.go |
| Parse | func | 宿主Go在用 | 5 | 1 | datakit,gdfkit,mapkit,more,more-coder,more-stocker | cmd,unitTest | internal\kittextedit\kittextedit.go |
| PathExists | func | 宿主Go在用 | 1 | 1 | more-daily | cmd,unitTest | internal\kitfile\kitfile.go |
| ProcessStart | func | 宿主Go在用 | 1 | 0 | gdfkit | cmd,unitTest | pkg\morekit\morekit_device.go |
| PullModel | func | 宿主Go在用 | 2 | 2 | more,more-coder | unitTest | internal\kitllm\kitllm_online.go |
| Query | method | 宿主Go在用 | 15 | 3 | datakit,gdf_ceip,gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-language,more-resource,more-stocker,more-tool | unitTest | internal\kitdb\pgsql.go |
| QueryRow | method | 宿主Go在用 | 2 | 0 | datakit,gdfkit | unitTest | pkg\unitTest\device_test.go |
| Raw | method | 宿主Go在用 | 2 | 1 | gdfkit,more | unitTest | pkg\unitTest\device_test.go |
| ReadFile | func | 宿主Go在用 | 8 | 1 | datakit,gdfkit,mapkit,more,more-book,more-coder,more-language,more-stocker | unitTest | internal\kitfile\kitfile.go |
| Remove | method | 宿主Go在用 | 7 | 16 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-web | cmd,unitTest | internal\kitrepository\kitrepository.go |
| RemoveSysUser | method | 宿主Go在用 | 1 | 14 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool | unitTest | pkg\morekit\morekit_service_sys_user.go |
| ReplaceRolePermis | method | 宿主Go在用 | 1 | 14 | gdfkit,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-web | unitTest | pkg\morekit\morekit_service_sys_role_permis.go |
| RepositorySetLogger | func | 宿主Go在用 | 14 | 1 | more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool | unitTest | pkg\morekit\morekit_storage.go |
| RequireRootOrSystem | func | 宿主Go在用 | 11 | 0 | more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-language,more-project,more-resource,more-tool | unitTest | pkg\morekit\morekit_service_sys_role_permis.go |
| ResizeCentered | func | 宿主Go在用 | 12 | 0 | more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool |  | shell\box.go |
| ResolveApprovers | method | 宿主Go在用 | 1 | 4 | gdfkit,more-api,more-daily,more-empty,more-web | unitTest | pkg\morekit\morekit_service_biz_approval_flow.go |
| Rows | type | 宿主Go在用 | 3 | 0 | datakit,more,more-book | unitTest | internal\kitdb\kitdb.go |
| RowsAffected | method | 宿主Go在用 | 3 | 0 | datakit,gdfkit,more |  | internal\kitdb\pgsql.go |
| Run | func | 宿主Go在用 | 17 | 2 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-web | unitTest | shell\shell.go |
| Save | method | 宿主Go在用 | 2 | 4 | gdf_ceip,gdfkit,more,more-coder,more-daily,more-stocker | unitTest | internal\kitsnapshot\kitsnapshot_sqlite.go |
| SaveApprovalFlow | method | 宿主Go在用 | 1 | 4 | gdfkit,more-api,more-daily,more-empty,more-web | unitTest | pkg\morekit\morekit_service_biz_approval_flow.go |
| SaveFilePath | func | 宿主Go在用 | 13 | 0 | more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool |  | shell\box.go |
| Scan | method | 宿主Go在用 | 14 | 1 | datakit,gdf_ceip,gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-language,more-resource,more-stocker,more-tool | unitTest | internal\kitdb\pgsql.go |
| SeedConfig | type | 宿主Go在用 | 15 | 0 | more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool |  | pkg\morekit\morekit_seed.go |
| SeedModuleReset | func | 宿主Go在用 | 4 | 0 | more,more-api,more-empty,more-stocker | unitTest | pkg\morekit\morekit_seed.go |
| SeedModuleResetWith | func | 宿主Go在用 | 11 | 0 | more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-language,more-project,more-resource,more-tool | unitTest | pkg\morekit\morekit_seed.go |
| SeedSpecs | func | 宿主Go在用 | 11 | 0 | more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-language,more-project,more-resource,more-tool |  | pkg\morekit\morekit_seed.go |
| SeedSysData | func | 宿主Go在用 | 4 | 0 | more,more-api,more-empty,more-stocker |  | pkg\morekit\morekit_seed.go |
| SelectDirectoryPath | func | 宿主Go在用 | 12 | 0 | more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-language,more-project,more-resource,more-stocker,more-tool |  | shell\box.go |
| ServeHTTP | method | 宿主Go在用 | 1 | 1 | more-daily,more-web |  | shell\shell_test.go |
| SetCategoryColumnMap | func | 宿主Go在用 | 1 | 0 | gdfkit | unitTest | pkg\morekit\morekit_manager.go |
| SetDBManager | func | 宿主Go在用 | 1 | 1 | gdfkit,more-daily | unitTest | internal\kitrepository\kitrepository.go |
| SetFeatureFlagHook | func | 宿主Go在用 | 3 | 0 | more-api,more-daily,more-empty |  | pkg\morekit\morekit_manager.go |
| SetFeatureFlags | func | 宿主Go在用 | 1 | 1 | more-api,more-daily | unitTest | pkg\morekit\morekit_manager.go |
| SetIsOnline | func | 宿主Go在用 | 2 | 1 | more,more-daily,more-stocker |  | pkg\morekit\morekit_manager.go |
| SetMaximise | func | 宿主Go在用 | 11 | 0 | more-artint,more-book,more-business,more-coder,more-confucianism,more-education,more-language,more-project,more-resource,more-stocker,more-tool |  | shell\box.go |
| SetPGDBManager | func | 宿主Go在用 | 3 | 0 | gdfkit,more,more-stocker |  | internal\kitrepository\kitrepository.go |
| SetWindowTitle | func | 宿主Go在用 | 13 | 12 | more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool |  | shell\box.go |
| SnapshotLoadOrEmpty | func | 宿主Go在用 | 1 | 0 | more-coder | unitTest | pkg\morekit\morekit_storage.go |
| SPA | func | 宿主Go在用 | 1 | 0 | more-web |  | http\spa.go |
| SQL | func | 宿主Go在用 | 12 | 15 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-tool,more-ui,more-web | unitTest | internal\kitschema\kitschema.go |
| SqlQuote | func | 宿主Go在用 | 1 | 0 | more | unitTest | internal\kitutility\kitutility.go |
| StandardServices | func | 宿主Go在用 | 15 | 0 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool |  | shell\services.go |
| StartProcess | func | 宿主Go在用 | 1 | 1 | gdfkit |  | internal\kitdevice\kitdevice.go |
| Store | type | 宿主Go在用 | 15 | 1 | gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool |  | internal\kitsnapshot\kitsnapshot.go |
| SubmitBizApproval | method | 宿主Go在用 | 2 | 3 | more-api,more-daily,more-empty,more-web | unitTest | pkg\morekit\morekit_service_biz_approval.go |
| SyncApprovalMenus | func | 宿主Go在用 | 1 | 0 | more-api |  | pkg\morekit\morekit_seed.go |
| SyncCurrentUserInfo | method | 宿主Go在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool | unitTest | pkg\morekit\morekit_global_service.go |
| SysAction | type | 宿主Go在用 | 1 | 2 | gdf_ceip,more-api,more-ui | cmd,unitTest | internal\kitrepository\sys_action.go |
| SysCategory | type | 宿主Go在用 | 2 | 2 | gdfkit,more,more-api,more-ui | cmd,unitTest | internal\kitrepository\sys_category.go |
| SysDB | func | 宿主Go在用 | 11 | 0 | more-artint,more-book,more-business,more-coder,more-confucianism,more-education,more-empty,more-language,more-project,more-resource,more-tool |  | pkg\morekit\morekit_manager.go |
| SysDict | type | 宿主Go在用 | 1 | 1 | gdf_ceip,more-api | cmd,unitTest | internal\kitrepository\sys_dict.go |
| SysDictDto | type | 宿主Go在用 | 1 | 4 | gdfkit,more,more-api,more-daily,more-ui | unitTest | internal\kitrepository\sys_dict.go |
| SysDictQuery | type | 宿主Go在用 | 1 | 4 | gdfkit,more,more-api,more-daily,more-ui |  | internal\kitrepository\sys_dict.go |
| SysLog | type | 宿主Go在用 | 1 | 1 | gdf_ceip,more-api | cmd,unitTest | internal\kitrepository\sys_log.go |
| SysOrg | type | 宿主Go在用 | 1 | 1 | gdf_ceip,more-api | cmd,unitTest | internal\kitrepository\sys_org.go |
| SysOrgDto | type | 宿主Go在用 | 1 | 6 | gdf_ceip,gdfkit,more,more-api,more-daily,more-empty,more-ui | unitTest | internal\kitrepository\sys_org.go |
| SysRole | type | 宿主Go在用 | 1 | 1 | gdf_ceip,more-api | cmd,unitTest | internal\kitrepository\sys_role.go |
| SysRoleDto | type | 宿主Go在用 | 1 | 4 | gdfkit,more,more-api,more-daily,more-ui | unitTest | internal\kitrepository\sys_role.go |
| SysRolePermis | type | 宿主Go在用 | 1 | 1 | gdf_ceip,more-api | cmd,unitTest | internal\kitrepository\sys_role_permis.go |
| SysRolePermisDto | type | 宿主Go在用 | 1 | 4 | gdfkit,more,more-api,more-daily,more-ui | unitTest | internal\kitrepository\sys_role_permis.go |
| SystemContext | func | 宿主Go在用 | 1 | 0 | more-api | unitTest | pkg\morekit\morekit_manager.go |
| SysUser | type | 宿主Go在用 | 1 | 1 | gdf_ceip,more-api | cmd,unitTest | internal\kitrepository\sys_user.go |
| SysUserDto | type | 宿主Go在用 | 2 | 5 | gdfkit,more,more-api,more-daily,more-ui,more-web | unitTest | internal\kitrepository\sys_user.go |
| SysUserOrgRole | type | 宿主Go在用 | 1 | 0 | more-api | cmd,unitTest | internal\kitrepository\sys_user_org_role.go |
| SysUserQuery | type | 宿主Go在用 | 2 | 17 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-ui,more-web | unitTest | internal\kitrepository\sys_user.go |
| Tables | func | 宿主Go在用 | 2 | 0 | datakit,gdfkit | unitTest | internal\kitschema\kitschema.go |
| TextEditApplyProject | func | 宿主Go在用 | 1 | 0 | more-coder |  | pkg\morekit\morekit_file.go |
| TextEditContainsPlaceholder | func | 宿主Go在用 | 1 | 0 | more-coder | unitTest | pkg\morekit\morekit_file.go |
| TextEditParse | func | 宿主Go在用 | 1 | 0 | more-coder | unitTest | pkg\morekit\morekit_file.go |
| TextEditParseProject | func | 宿主Go在用 | 1 | 0 | more-coder |  | pkg\morekit\morekit_file.go |
| TextEditValidateAtPath | func | 宿主Go在用 | 1 | 0 | more-coder | unitTest | pkg\morekit\morekit_file.go |
| TextEditValidateProjectAtPath | func | 宿主Go在用 | 1 | 0 | more-coder |  | pkg\morekit\morekit_file.go |
| Tool | type | 宿主Go在用 | 1 | 1 | more-tool | cmd | internal\kitllm\kitllm.go |
| ToString | func | 宿主Go在用 | 2 | 0 | datakit,more |  | pkg\morekit\morekit_facade.go |
| UpAvatar | method | 宿主Go在用 | 1 | 16 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-web | unitTest | pkg\morekit\morekit_service_sys.go |
| UpPwd | method | 宿主Go在用 | 1 | 15 | gdfkit,more,more-api,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool | unitTest | pkg\morekit\morekit_service_sys.go |
| UserId | method | 宿主Go在用 | 5 | 1 | gdf_ceip,gdfkit,more,more-api,more-confucianism,more-resource | cmd,unitTest | internal\kitrepository\sys_user.go |
| ValidateOllamaModel | func | 宿主Go在用 | 1 | 1 | more-coder |  | internal\kitllm\kitllm_install.go |
| Value | method | 宿主Go在用 | 5 | 17 | gdf_ceip,gdfkit,more,more-artint,more-book,more-business,more-coder,more-confucianism,more-daily,more-education,more-empty,more-language,more-project,more-resource,more-stocker,more-tool,more-web | cmd,unitTest | internal\kityaml\kityaml.go |
| Where | type | 宿主Go在用 | 3 | 2 | gdfkit,more,more-daily,more-language |  | internal\kitrepository\kitrepository.go |
| WithCurrentUser | func | 宿主Go在用 | 1 | 0 | more-api | unitTest | internal\kitrepository\crud.go |
| WithdrawBizApproval | method | 宿主Go在用 | 2 | 3 | more-api,more-daily,more-empty,more-web | unitTest | pkg\morekit\morekit_service_biz_approval.go |
| WriteFile | func | 宿主Go在用 | 8 | 2 | datakit,gdfkit,mapkit,more,more-coder,more-daily,more-language,more-web | unitTest | internal\kitfile\kitfile.go |

## 治理结论（2026-12-22）

- 导出符号 1019 个：路由在用 116、宿主 Go 在用 221、前端绑定在用 60、单测在用 493、示例在用 4、宿主零引用 125。
- 宿主零引用里绝大多数在本仓内部仍有实现级调用（内部包被门面引用、被单测引用），不是死代码；真死需同时满足「宿主零引用」与「本仓除声明外零引用」。
- 真正的「宿主零引用 + 本仓除声明外零引用」只有 2 个：`EncMachineKeyHex`、`LangGoInstallCandidates`。二者是作者明确保留的门面函数（历史清理提交已被回滚），**本次不删**。
- 因此本轮**不删除任何导出符号**：`more-api` 的 `handlers` 已把 23 个「疑似零调用」服务方法注册成 HTTP 路由（如 `/SingleSysRole`、`/CountBizApproval`），删掉会直接编译失败并丢接口。

---
