// Package greet 是最简单的 Wails 服务示例：一个导出方法，生成 bindings 后前端可直接调用。
//
// 不需要该示例时删除本目录，以及 main.go 中的注册行即可。
package greet

// GreetService 示例服务（通过 Wails bindings 暴露）。
type GreetService struct{}

// Greet 返回问候语。
func (g *GreetService) Greet(name string) string {
	return "Hello " + name + "!"
}
