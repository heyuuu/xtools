package main

import (
	"fmt"
	"net"
	"testing"
)

// reserveConsecutivePorts 在本机预占 n 个连续端口，用于稳定构造占用/扫描测试场景。
func reserveConsecutivePorts(t *testing.T, n int) (int, []net.Listener) {
	t.Helper()
	for base := 36600; base < 46600; base += n {
		lns := make([]net.Listener, 0, n)
		ok := true
		for i := range n {
			ln, err := net.Listen("tcp", fmt.Sprintf("%s:%d", defaultHost, base+i))
			if err != nil {
				ok = false
				break
			}
			lns = append(lns, ln)
		}
		if ok {
			t.Cleanup(func() {
				for _, ln := range lns {
					_ = ln.Close()
				}
			})
			return base, lns
		}
		for _, ln := range lns {
			_ = ln.Close()
		}
	}
	t.Fatalf("could not reserve %d consecutive ports", n)
	return 0, nil
}

func TestListenExplicit(t *testing.T) {
	base, lns := reserveConsecutivePorts(t, 1)

	// 端口被占用时显式指定必须直接报错，不能顺延
	if ln, gotPort, err := listen(defaultHost, base, true); err == nil {
		_ = ln.Close()
		t.Fatalf("expected error on occupied port %d, got bound port %d", base, gotPort)
	}

	// 释放后应精确绑定到该端口
	_ = lns[0].Close()
	ln, gotPort, err := listen(defaultHost, base, true)
	if err != nil {
		t.Fatalf("unexpected error binding free port %d: %v", base, err)
	}
	defer func() { _ = ln.Close() }()
	if gotPort != base {
		t.Fatalf("expected port %d, got %d", base, gotPort)
	}
}

func TestListenExplicitInvalidPort(t *testing.T) {
	for _, p := range []int{-1, 0, 65536} {
		ln, gotPort, err := listen(defaultHost, p, true)
		if err == nil {
			_ = ln.Close()
			t.Fatalf("expected error for invalid port %d, got port %d", p, gotPort)
		}
	}
}

func TestListenFromSkipsOccupied(t *testing.T) {
	// 预占 3 个连续端口，释放第 3 个，期望扫描跳过前两个并命中第 3 个
	base, lns := reserveConsecutivePorts(t, 3)
	_ = lns[2].Close()

	ln, gotPort, err := listenFrom(defaultHost, base, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer func() { _ = ln.Close() }()
	if gotPort != base+2 {
		t.Fatalf("expected port %d, got %d", base+2, gotPort)
	}
}

func TestListenFromExhausted(t *testing.T) {
	base, _ := reserveConsecutivePorts(t, 2)

	ln, gotPort, err := listenFrom(defaultHost, base, 2)
	if err == nil {
		_ = ln.Close()
		t.Fatalf("expected error when all ports in range are occupied, got port %d", gotPort)
	}
}
