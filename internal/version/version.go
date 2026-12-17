// Package version 保存构建期经 -ldflags -X 注入的身份信息，由 /version 对外暴露。
package version

var (
	appID     = "freshman-request-mocking"
	sourceSHA = "dev"
	buildID   = "dev"
)

// Info 返回当前构建的身份字段。
func Info() map[string]string {
	return map[string]string{
		"app_id":     appID,
		"source_sha": sourceSHA,
		"build_id":   buildID,
	}
}
