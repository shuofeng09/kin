package server

// Server 服务器
type Server interface {
	// Serve 阻塞式提供服务
	// 因此应在一个独立协程内启动服务器，而不是阻塞主协程
	Serve() error
	// GracefulStop 阻塞式优雅关闭
	// 此函数应在Serve下执行并阻塞协程，直到接收到程序终止信号
	// 推荐的退出流程是
	// 停止外部请求 -> 数据持久化 -> 释放资源 -> 关闭服务
	// GracefulStop主要关注释放资源
	GracefulStop() error
	// Type 显示返回协议类型
	Type() string
}
