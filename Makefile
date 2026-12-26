# 斗拱 Dougong — build entry points (git-bash / linux make)

GO ?= go
# 本机可执行文件的后缀：Windows 上是 .exe，其他平台为空。
EXE := $(shell $(GO) env GOEXE)
# 漏洞扫描用的 govulncheck 版本，与 .github/workflows/ci.yml 保持一致。
GOVULNCHECK := golang.org/x/vuln/cmd/govulncheck@v1.10.0
# 禁 shell 拼接检查的豁免登记清单。路径相对 backend/，因为检查是在 backend/ 下运行的。
NOSHELL_ALLOWLIST := ../.github/noshellcheck/allowlist.txt

.PHONY: web build-linux build-dev dev test test-linux check e2e check-noshell vuln help-data help-check web-site

web: ## Build frontend and sync into backend/web/dist (go:embed source)
	cd frontend && pnpm install && pnpm run build
	rm -rf backend/web/dist
	cp -r frontend/dist backend/web/dist
	touch backend/web/dist/.gitkeep

build-linux: web ## Cross-compile static linux/amd64 single binary (frontend embedded)
	mkdir -p release
	cd backend && GOOS=linux GOARCH=amd64 $(GO) build -trimpath -ldflags "-s -w" -o ../release/dougong-linux-amd64 ./cmd/dougong

build-dev: web ## 本机开发二进制 backend/dougong(.exe)，内嵌前端；e2e 与本机联调用
	cd backend && $(GO) build -o dougong$(EXE) ./cmd/dougong

dev: ## Frontend dev mode (Vite dev server proxying the Go backend)
	cd frontend && pnpm run dev

# Windows 本机原生 go test 会因测试里的通配地址端口探测被防火墙反复弹窗
# （go test 每次编译到新临时路径，防火墙按 exe 路径记规则）；统一走 Linux
# 语义（交叉编译测试二进制并在 WSL 执行），同时与 CI 对齐。
# 详见 scripts/test-linux.sh 头注释。
ifeq ($(OS),Windows_NT)
test: test-linux
else
test: ## Full backend test suite
	cd backend && $(GO) test ./...
endif

test-linux: ## 后端测试（Linux 语义：交叉编译 + WSL 执行；PKG=./internal/... 限定包）
	MSYS_NO_PATHCONV=1 bash scripts/test-linux.sh $(PKG)

check: ## go build + vet
	cd backend && $(GO) build ./... && $(GO) vet ./...

e2e: build-dev ## Playwright 冒烟：登录、全部侧栏页巡检、关键读操作（详见 e2e/README.md）
	cd e2e && pnpm install --frozen-lockfile && pnpm exec playwright test

check-noshell: ## 禁止用 shell 字符串拼接执行外部命令的检查（与 CI 是同一条命令）
	cd backend && $(GO) run ./cmd/noshellcheck -allowlist $(NOSHELL_ALLOWLIST) .

vuln: ## 漏洞扫描（需联网）：govulncheck 找出代码调用到的漏洞，vulnpolicy 按严重度分级
	cd backend && out=$$(mktemp -d) && \
		echo "扫描输出保存在 $$out" && \
		$(GO) run $(GOVULNCHECK) -json ./... > "$$out/scan.json" && \
		{ $(GO) run ./cmd/vulnpolicy enrich -in "$$out/scan.json" -out "$$out/advisories.tsv"; true; } && \
		$(GO) run ./cmd/vulnpolicy check -in "$$out/scan.json" -advisories "$$out/advisories.tsv"

help-data: ## 生成错误码目录校验产物 docs/help/generated/error-codes.json（helpgen export）
	go run ./backend/cmd/helpgen export

help-check: ## 帮助内容与错误码门禁：helpgen check + scripts/help verify + node --test（api-help §3.6.4）
	go run ./backend/cmd/helpgen check
	node scripts/help/cli.mjs verify
	node --test scripts/help/__tests__/

web-site: ## 构建官网静态站 site/dist（独立 pnpm 工程；锁文件 frozen）
	cd site && pnpm install --frozen-lockfile && pnpm run build
