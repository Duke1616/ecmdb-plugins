package bootstrap

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"

	common_grpc "github.com/Duke1616/ecmdb-plugins/pkg/grpc"
	"github.com/Duke1616/ecmdb/pkg/plugin"
	"github.com/Duke1616/ecmdb/pkg/plugin/types"
	"github.com/Duke1616/eiam/pkg/web/capability"
	"github.com/Duke1616/eiam/pkg/web/capability/syncer"
	httpreporter "github.com/Duke1616/eiam/pkg/web/capability/syncer/http"
	"github.com/Duke1616/eiam/pkg/web/middleware"
	"github.com/Duke1616/eiam/pkg/web/sdk"
	"github.com/ecodeclub/ekit/retry"
	"github.com/gin-gonic/gin"
	"github.com/gotomicro/ego/core/elog"
	"github.com/gotomicro/ego/server/egin"
	"github.com/spf13/viper"
)

// IPlugin 定义通用插件契约接口
type IPlugin interface {
	ID() string                             // 插件唯一标识符，例如 builtin.ssh
	Name() string                           // 插件名称，例如 ssh
	Definition() (plugin.Definition, error) // 插件对应的自描述信息
	capability.PrivateRouteHandler          // 受控路由声明，公开/仅登录路由可按需补充 PublicRoutes/IdentityRoutes
}

type Options struct {
	Plugin              IPlugin
	Resolver            *common_grpc.Resolver
	Upstream            string // 插件对外注册的反代物理地址，如 http://127.0.0.1:18080
	StaticDist          string // 静态文件目录物理路径，例如 "./plugins/ssh/frontend/dist"
	Listener            net.Listener
	PermissionProviders []capability.PermissionProvider
	WebSocketPaths      []string // 允许跳过全局 Header 鉴权并在会话池自鉴权的 WebSocket 路径白名单
}

// PluginApp 统一包装插件生命周期的公共 App 容器
type PluginApp struct {
	Web      *egin.Component
	Resolver *common_grpc.Resolver
	pluginID string
	upstream string
}

// NewPluginApp 一键实例化并自动装配插件 Web 容器及依赖
func NewPluginApp(opt Options) *PluginApp {
	server := egin.DefaultContainer().Build(egin.WithListener(opt.Listener))
	server.Engine.ContextWithFallback = true

	// 1. 注入通用的 AccessLogger 与 CORS 中间件
	server.Use(middleware.AccessLogger(), middleware.NewCorsBuilder().Build())

	// 2. 自动注册公共声明端点 (自描述与其健康检查)
	server.Engine.GET(types.WellKnownPath, gin.WrapH(plugin.DefinitionHandler(opt.Plugin)))
	server.Engine.GET("/healthz", func(ctx *gin.Context) {
		ctx.PureJSON(http.StatusOK, gin.H{
			"status":    "ok",
			"plugin_id": opt.Plugin.ID(),
		})
	})

	// 3. 自动托管静态资源目录
	if opt.StaticDist != "" {
		server.Engine.Static("/static", opt.StaticDist)
	}

	// 4. 装配 EIAM 能力路由注册表：受控路由必须显式绑定能力声明，前缀对齐网关转发路径
	// NOTE: WebSocket 协议升级请求（如 /terminal/ws 与 /sftp/upload/ws）依赖基于 POST /connect 授权发放的
	// 临时 Ticket（session_id）并在会话池中自鉴权，且浏览器原生 WebSocket 无法自定义请求头，因此放行握手请求
	runtimePrefix := "/api/plugin-runtime/" + opt.Plugin.ID()
	policySDK := sdk.NewSDK(
		sdk.WithPathPrefix(runtimePrefix),
		sdk.WithServiceToken(viper.GetString("policy.discovery_token")),
	)
	registry := capability.NewRouteRegistry(server.Engine)
	routes := registry.Mount(capability.MountOptions{
		Authenticated: []gin.HandlerFunc{skipWebSocket(policySDK.CheckLogin(), opt.WebSocketPaths)},
		Authorize:     []gin.HandlerFunc{skipWebSocket(policySDK.AuthorizeWithRoutes(registry), opt.WebSocketPaths)},
	}, func(r *capability.Routes) {
		r.MountHandlers(opt.Plugin)
	})

	// 5. 异步向 EIAM 动态同步资产策略权限定义
	permSyncer := syncer.New(httpreporter.New())
	go func() {
		time.Sleep(time.Second)
		if err := permSyncer.WithOption(
			capability.WithSource(opt.Plugin.ID()),
			capability.WithAPIPathPrefix(runtimePrefix),
			capability.WithPermissions(opt.PermissionProviders...),
			capability.WithRouteRegistry(routes),
		).Sync(context.Background()); err != nil {
			elog.Error("EIAM 资产注册同步失败", elog.FieldErr(err))
		}
	}()

	resolver := opt.Resolver

	return &PluginApp{
		Web:      server,
		Resolver: resolver,
		pluginID: opt.Plugin.ID(),
		upstream: opt.Upstream,
	}
}

// Register 执行统一的主动动态握手注册（利用 ekit 重试策略，重试 3 次）
func (a *PluginApp) Register(ctx context.Context) error {
	if a.upstream == "" {
		elog.Warn("upstream 未配置，跳过动态握手注册，请检查配置文件")
		return nil
	}

	strategy, err := retry.NewFixedIntervalRetryStrategy(time.Second, 3)
	if err != nil {
		return fmt.Errorf("创建重试策略失败: %w", err)
	}

	err = retry.Retry(ctx, strategy, func() error {
		regErr := a.Resolver.RegisterPlugin(ctx, a.pluginID, a.upstream)
		if regErr != nil {
			elog.Warn("动态注册插件失败，准备重试", elog.FieldErr(regErr))
			return regErr
		}
		elog.Info("动态注册插件元数据成功", elog.String("plugin_id", a.pluginID), elog.String("upstream", a.upstream))
		return nil
	})

	if err != nil {
		return fmt.Errorf("动态注册插件在重试后依然失败: %w", err)
	}

	return nil
}

// skipWebSocket 包装鉴权中间件，允许白名单内的 WebSocket 升级请求跳过鉴权
func skipWebSocket(handler gin.HandlerFunc, allowedPaths []string) gin.HandlerFunc {
	if len(allowedPaths) == 0 {
		return handler
	}

	return func(ctx *gin.Context) {
		if strings.EqualFold(ctx.GetHeader("Upgrade"), "websocket") {
			reqPath := ctx.Request.URL.Path
			if slices.ContainsFunc(allowedPaths, func(p string) bool {
				return reqPath == p || strings.HasSuffix(reqPath, p)
			}) {
				return
			}
		}
		handler(ctx)
	}
}
