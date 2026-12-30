package znet

import (
	"fmt"
	"time"
)

// iserver 接口实现，定义一个Server服务类
type Server struct {
	// 服务器的名称
	Name string
	// tcp4 or other
	IPVersion string
	// 服务绑定的IP地址
	IP string
	// 服务绑定的端口
	Port int
}

// ==============实现ziface里的全部接口方法==================
func (s *Server) Start() {
	fmt.Printf("[START] Server listenner at IP: %s, Port %d, is starting\\n", s.IP, s.Port)

	// 开启一个go去做服务端linster业务
	go func() {
		// 1.获取一个TCP的Addr

		// 2，监听服务器地址

		// 3.启动server网络连接业务
	}()

}

func (s *Server) Stop() {
	fmt.Printf("[STOP] Zinx server , name", s.Name)

	// TODO Server.Stop() 将其它需要清理的链接信息或其它信息 也一并停止或者清理

}

func (s *Server) Serve() {

	s.Start()

	// TODO Server.Serve() 是否在启动服务的时候 还要处理其它的事情呢 可以在这里添加

	// 阻塞，否则主go退出，listenner的go将会退出
	for {
		time.Sleep(10 * time.Second)
	}

}

func NewServer(name string) *Server {
	s := &Server{
		Name:      name,
		IPVersion: "tcp4",
		IP:        "0.0.0.0",
		Port:      8999,
	}
	return s
}
