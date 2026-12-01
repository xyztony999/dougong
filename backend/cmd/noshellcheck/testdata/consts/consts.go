// 夹具：常量解析——包级常量、链式常量、函数内常量、拼接，以及被参数/局部变量遮蔽的同名常量。
package consts

import (
	"context"
	"os/exec"
)

const (
	shell     = "bash"
	chained   = shell
	nginx     = "nginx"
	nginxConf = "/etc/nginx/nginx.conf"
)

func pick() string { return "nginx" }

func packageConst(ctx context.Context) {
	exec.CommandContext(ctx, shell, "-c", "x")   // want NOSHELL001
	exec.CommandContext(ctx, chained, "-c", "x") // want NOSHELL001
}

func concatenated(ctx context.Context) {
	exec.CommandContext(ctx, "/bin/"+"sh", "-c", "x") // want NOSHELL001
}

func localConst(ctx context.Context) {
	const local = "sh"
	exec.CommandContext(ctx, local, "-c", "x") // want NOSHELL001
}

func topLevel() {
	exec.CommandContext(context.Background(), chained, "-c", "x") // want NOSHELL001
}

// 形参与包级常量同名：按运行时值处理，不能把常量 "nginx" / "bash" 套上去。
// 名字像 shell → 001；不像 → 002（若误认成常量会降成复核级 003）。
func shadowedByParam(ctx context.Context, shell string, nginx string, conf string) {
	exec.CommandContext(ctx, shell, "-c", conf) // want NOSHELL001
	exec.CommandContext(ctx, nginx, "-c", conf) // want NOSHELL002
}

func shadowedByLocalVar(ctx context.Context, conf string) {
	nginx := pick()
	exec.CommandContext(ctx, nginx, "-c", conf) // want NOSHELL002
}

// 没被遮蔽时仍是常量：nginx 是已知非 shell 程序 → 复核级；没有命令串开关则无命中。
func notShadowed(ctx context.Context, conf string) {
	exec.CommandContext(ctx, nginx, flagConst())
	exec.CommandContext(ctx, nginx, "-c", nginxConf) // want NOSHELL003
	exec.CommandContext(ctx, nginx, "-c", conf)      // want NOSHELL003
}

func flagConst() string { return "-t" }
