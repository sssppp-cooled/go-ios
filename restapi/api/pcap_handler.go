package api

import (
	"log"
	"strconv"

	"github.com/danielpaulus/go-ios/ios"
	"github.com/danielpaulus/go-ios/ios/pcap"
	"github.com/gin-gonic/gin"
)

// PcapStreamHandler 处理流式抓包请求
func PcapStreamHandler(c *gin.Context) {
	device, err := ios.GetDevice(c.Param("udid"))
	if err != nil {
		c.String(500, "Device not found")
		return
	}

	pidStr := c.DefaultQuery("pid", "0")
	pid, _ := strconv.ParseInt(pidStr, 10, 32)
	procName := c.Query("proc")

	// 告诉客户端这是一个 pcap 文件流
	c.Header("Content-Type", "application/vnd.tcpdump.pcap")
	c.Header("Content-Disposition", "attachment; filename=\"live_stream.pcap\"")
	
	// 核心对接：把 Gin 的 c.Writer 传给底层的 w
	if err := pcap.StartToWriter(device, c.Writer, int32(pid), procName); err != nil {
		log.Printf("PCAP stream stopped: %v\n", err)
	}
}
