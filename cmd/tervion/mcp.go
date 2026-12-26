package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/qist/tervion/internal/mcp"
)

// runMCP 是 `tervion mcp` 子命令入口：以 stdio 传输运行只读诊断与受控 A 级写操作的 MCP Server，
// 供 AI 客户端（Codex / Claude / OpenCode 等）通过 API Token 调用面板管理 API。
//
// 配置优先级：命令行 flag > 环境变量（TERVION_MCP_URL / TERVION_MCP_TOKEN）。
// stdout 只用于 MCP 协议消息，提示与错误一律写 stderr。
func runMCP(args []string) {
	fs := flag.NewFlagSet("mcp", flag.ExitOnError)
	serverURL := fs.String("server", "", "TERVION 面板根地址，如 https://panel.example.com（环境变量 TERVION_MCP_URL）")
	token := fs.String("token", "", "API Token，tv_ 前缀（环境变量 TERVION_MCP_TOKEN）")
	insecure := fs.Bool("insecure", false, "跳过 TLS 证书校验（仅用于本机/自签名面板）")
	showVersion := fs.Bool("version", false, "打印版本后退出")
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}
	if *showVersion {
		fmt.Printf("tervion mcp %s\n", Version)
		return
	}
	if *serverURL == "" {
		*serverURL = os.Getenv("TERVION_MCP_URL")
	}
	if *token == "" {
		*token = os.Getenv("TERVION_MCP_TOKEN")
	}
	if *serverURL == "" || *token == "" {
		fmt.Fprintln(os.Stderr, "tervion mcp: 需要 --server（或 TERVION_MCP_URL）与 --token（或 TERVION_MCP_TOKEN）")
		fmt.Fprintln(os.Stderr, "提示：在面板用管理员登录后调用 POST /api/v1/auth/api-tokens 创建令牌（只读 scope=read；受控写入 scope=write 并配置 operation_allowlist，留空时默认拒绝所有写操作，唯一放行方式是显式设置 unrestricted_writes=true）")
		os.Exit(2)
	}

	client := mcp.NewClient(*serverURL, *token, *insecure)
	srv := mcp.NewServer(client, Version)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := srv.Run(ctx, &sdk.StdioTransport{}); err != nil && ctx.Err() == nil {
		fmt.Fprintf(os.Stderr, "tervion mcp: %v\n", err)
		os.Exit(1)
	}
}
