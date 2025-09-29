package utils

import (
    "context"
    "fmt"
    "runtime/debug"
)

// Recovery 捕获panic，可打印堆栈后，再度将异常抛出
func Recovery(ctx context.Context, panicAgain bool) {
    if e := recover(); e != nil {
        fmt.Printf("Catch Panic: %+v\nStackTrace:\n%s", e, debug.Stack())
        if panicAgain {
            panic(e)
        }
    }
}

// SafeGo 安全地开启协程，带上 ctx 是为了 recover 的时候可以将日志打印到流式日志上
func SafeGo(ctx context.Context, fun func()) {
    go func() {
        defer Recovery(ctx, false)
        fun()
    }()
}
