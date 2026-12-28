package router

import (
	"fmt"
	"net/http"
	"os"
	"runtime"
	"time"

	"github.com/duke-git/lancet/v2/maputil"
	assetfs "github.com/elazarl/go-bindata-assetfs"
	"github.com/gin-gonic/gin"
	"github.com/lgdzz/vingo-utils-v3/cli"
	"github.com/lgdzz/vingo-utils-v3/db"
	"github.com/lgdzz/vingo-utils-v3/moment"
	"github.com/lgdzz/vingo-utils-v3/redis"
	"github.com/lgdzz/vingo-utils-v3/vingo"
	"github.com/shirou/gopsutil/v3/process"
)

// Hook 路由钩子配置
type Hook struct {
	Option         HookOption
	RegisterRouter func(r *gin.Engine)
	BaseMiddle     func(c *gin.Context)
	LoadWeb        []WebItem           // 通过此配置将前端项目打包到项目中
	AllowMethods   map[string]struct{} // 默认支持get、post，如需额外其他方法在此处增加

}

// HookOption 路由配置
type HookOption struct {
	Name             string
	Port             int
	Copyright        string
	Debug            bool
	Database         *db.Api
	Redis            *redis.Api
	EnableIdempotent bool // 是否启用默认幂等处理，启用时需配置 Redis

	AllowCross     bool                // 是否允许跨域
	AllowCrossFunc func(r *gin.Engine) // 自定义允许跨域方法
	TrustedProxies []string            // 受信任代理，如果要获取真实ip，则需要配置nginx所在服务器的ip
	startTime      time.Time           // 启动时间
}

// WebItem 前端项目需要打包在二级目录，推荐：/web/
// 前端路由也要二级路径，与目录一致，/web/
// 前端请求接口不需要/api前缀代理
type WebItem struct {
	Route string
	FS    *assetfs.AssetFS // go-bindata-assetfs -pkg web -o router/web/bindata.go dist/...
}

// InitRouter 初始化路由
func InitRouter(hook *Hook) {
	if hook == nil {
		panic("路由配置不能为空")
	}
	var option = hook.Option
	if option.Debug {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	vingo.GinDebug = option.Debug

	// 定义允许的方法
	hook.AllowMethods = maputil.Merge(map[string]struct{}{
		// 默认支持的方法
		http.MethodGet:  {},
		http.MethodPost: {},
	}, hook.AllowMethods)

	r := gin.New()
	r.Use(gin.LoggerWithConfig(gin.LoggerConfig{Skip: skipRequestLog}), gin.Recovery())

	if option.AllowCrossFunc != nil {
		// 自定义允许跨域方法
		option.AllowCrossFunc(r)
	} else if option.AllowCross {
		// 使用默认跨域方法
		vingo.AllowCrossDomain(r)
	}

	_ = r.SetTrustedProxies(option.TrustedProxies)

	// 注册请求日志、异常处理、基础中间件，确保后续注册的路由全部生效
	r.Use(requestLogMiddleware(), vingo.ExceptionHandler, BaseMiddle(hook))
	if option.EnableIdempotent && option.Redis != nil {
		r.Use(Idempotent(option.Redis))
	}

	// 加载web前端
	for _, item := range hook.LoadWeb {
		if item.FS.Fallback == "" {
			item.FS.Fallback = "index.html"
		}
		r.GET(item.Route+"/*filepath", func(c *gin.Context) {
			// 前端静态资源请求不记录访问日志，避免日志噪音
			c.Set("skipRequestLog", true)
			handler := http.StripPrefix(item.Route, http.FileServer(item.FS))
			handler.ServeHTTP(c.Writer, c.Request)
		})
	}

	// 屏蔽搜索引擎爬虫
	vingo.ShieldRobots(r)

	// 404捕捉
	r.NoRoute(func(c *gin.Context) {
		context := vingo.Context{Context: c}
		context.Response(&vingo.ResponseData{Message: "404:Not Found", Error: 1})
	})

	// 注册基础路由
	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello!~")
	})

	r.GET("/console", func(c *gin.Context) {
		Console(c, option)
	})

	r.GET("/favicon.ico", func(c *gin.Context) {
		c.Status(204) // No Content
	})

	// 注册路由
	if hook.RegisterRouter == nil {
		fmt.Println("请实现hook.RegisterRouter")
		return
	}
	hook.RegisterRouter(r)

	fmt.Println("+------------------------------------------------------------+")
	fmt.Printf("+ 项目名称：%v\n", option.Name)
	fmt.Printf("+ 服务端口：%d\n", option.Port)
	fmt.Printf("+ 调试模式：%v\n", option.Debug)
	if option.Database != nil {
		fmt.Printf("+ %v：%v:%v db:%v\n", option.Database.Config.Driver, option.Database.Config.Host, option.Database.Config.Port, option.Database.Config.Dbname)
	}
	if option.Redis != nil {
		fmt.Printf("+ redis：%v:%v db:%v prefix:%v\n", option.Redis.Config.Host, option.Redis.Config.Port, option.Redis.Config.Select, option.Redis.Config.Prefix)
	}
	if option.Copyright == "" {
		option.Copyright = fmt.Sprintf("Copyright © %d lgdz", time.Now().Year())
	}

	option.startTime = time.Now()

	vingo.ApiAddress(option.Port)
	fmt.Printf("+ 启动时间：%v\n", option.startTime.Format(moment.DateTimeFormat))
	fmt.Printf("+ 技术支持：%v\n", option.Copyright)
	fmt.Println("+------------------------------------------------------------+")

	// 开启服务
	if err := r.Run(fmt.Sprintf(":%d", option.Port)); err != nil {
		panic(fmt.Sprintf("服务启动失败：%v", err))
	}
}

// Console 输出服务运行状况
func Console(c *gin.Context, option HookOption) {
	var memory uint64
	if p, err := process.NewProcess(int32(os.Getpid())); err == nil && p != nil {
		if mem, err := p.MemoryInfo(); err == nil && mem != nil {
			memory = mem.RSS
		}
	}

	ctx := vingo.Context{Context: c}
	c.JSON(200, gin.H{
		"Start Time":   option.startTime.Format(moment.DateTimeFormat),
		"Running Time": FormatDuration(option.startTime, time.Now()),
		"Use Memory":   vingo.FormatBytes(int64(memory), 2),
		"Goroutines":   runtime.NumGoroutine(),
		"Client IP":    ctx.GetRealClientIP(),
		"Version":      cli.Version,
	})
}

// FormatDuration 格式化运行时长
func FormatDuration(start, end time.Time) string {
	duration := end.Sub(start)

	// 取绝对值
	if duration < 0 {
		duration = -duration
	}

	days := int(duration.Hours()) / 24
	hours := int(duration.Hours()) % 24
	minutes := int(duration.Minutes()) % 60
	seconds := int(duration.Seconds()) % 60

	return fmt.Sprintf("%d天 %d时 %d分 %d秒", days, hours, minutes, seconds)
}
