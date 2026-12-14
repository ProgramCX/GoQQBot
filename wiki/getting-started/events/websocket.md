# 通过 WebSocket 接收事件

WebSocket 适合通过网关接收事件。SDK 在运行时获取网关地址，处理 Hello、Identify/Resume、心跳和重连。该模式无需配置 `server`，也不会启动 HTTP 监听。

## 配置连接

在配置中选择 `websocket` 并填写事件 intents。

```yaml
bot:
  appId: "your-app-id"
  appSecret: "your-app-secret"

connection:
  mode: websocket
  websocket:
    intents:
      - GROUP_AND_C2C_EVENT
      - INTERACTION
    dialTimeout: 10s
    reconnect:
      initialDelay: 1s
      maxDelay: 30s
    shard:
      id: 0
      total: 1

runtime:
  pool:
    workers: 10
    queueSize: 100
```

配合[快速开始](../quick-start.md)中的程序运行。SDK 发送心跳并缓存 Access Token。订阅 `INTERACTION` 可接收[交互回调](../../server-api/messages/interactions/button-callbacks.md)。如果普通命令按钮只把命令填入输入框，就不会触发交互回调。

## 重连与会话恢复

连接暂时中断时，SDK 会用指数退避策略重连，逐次延长等待时间并加入少量随机延迟。

- 登录成功后，重连等待时间恢复为初始值。
- 取消上下文会结束连接、读取协程及等待。

心跳报告最近收到的事件序号。恢复会话（Resume）使用完成水位线（watermark），即按投递顺序连续完成处理的最后一个序号。如果后面的事件先处理完，恢复位置仍停在尚未处理完的事件之前。旧连接上的任务完成后，不会更新新连接的恢复位置。



## 并发与过载

恢复窗口最多保存 `workers + queueSize` 条尚未计入恢复进度的事件投递记录。

队列或恢复窗口已满时，SDK 会关闭连接，并等待一段时间再重连。恢复时使用已确认的处理进度，未接收的事件不会计入。处理函数正常返回、返回错误或发生 panic，都表示本次处理尝试已经结束。





## 注意事项

各消息、管理及交互事件需要的订阅值见[各 Intent 对应的事件](intents.md)。选择接入方式时可参考[连接方式对比](connection.md)。

- 遇到无法恢复的认证、分片、订阅权限或 IP 限制错误时，SDK 会停止重连并返回错误。
- 在 Identify 阶段收到 `op 9` 后，SDK 会等待服务端发送关闭帧。等待时间取 `2s` 和 `dialTimeout` 中较短的一个。关闭帧中的原因可以帮助区分 IP 白名单限制和凭证错误。如果未收到原因，SDK 也会在超时后退出。
- SDK 将接收消息帧限制为 **4 MiB**。业务处理失败后，SDK 不会自动重试。
- 会话和处理进度只保存在内存中。进程重启或平台会话失效后，部分消息可能无法补回。恢复会话时，QQ 可能重新投递已处理但尚未计入水位线的事件，请按事件去重。
- 每个实例只连接一个分片。请为每个分片启动一个实例，各实例使用相同的 `shard.total` 和不同的 `id`。

## 另请参阅

[配置及已支持的 intents](../configuration.md) · [运行与关闭](../lifecycle.md) · [错误处理](../../logging/errors.md) · [官方连接维护、Identify、Resume 及心跳](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/event-emit.html)
