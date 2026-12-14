# 管理 Markdown 图片素材

图片只需上传一次。保存 QQ 返回的素材引用后，同一个机器人就能在多条 Markdown 消息中复用这张图片。

## 上传本地图片并展示

下面的处理函数在单聊和群聊里都能用。先上传图片，再用 `ctx.Reply` 把图片发到当前会话。

```go
package guide

import "github.com/ProgramCX/GoQQBot/shared/types"

func replyChart(ctx *types.Context, imagePath string) error {
	image, err := ctx.UploadMarkdownImageFile(ctx.RequestContext(), imagePath)
	if err != nil {
		return err
	}
	return ctx.Reply(image.Markdown("业务图表"))
}
```

`image.Markdown(...)` 返回一份 `message.Outgoing`。构造新消息时，可以在此基础上[加上按钮](interactions/buttons.md)、拼接文本片段，或开启图片转存校验。这些操作不会修改原消息。如果只需要在自定义模板中引用图片，可用 `MarkdownText(...)` 生成 Markdown 图片语法。

```go
package guide

import (
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func replySavedChart(ctx *types.Context, image message.ImageMaterial) error {
	inline, err := image.MarkdownText("分析图表")
	if err != nil {
		return err
	}
	return ctx.ReplyMarkdown("## 分析结果\n" + inline + "\n统计口径见业务说明。")
}
```

再次发送时，SDK 只提交素材引用，无需重新上传图片。

## 与业务服务结合

如果图表已经生成在内存里，用 `bytes.Reader` 就能直接上传，省去临时文件。下面的函数可以放在业务服务里直接调用。上传后可以保存素材，留到需要时再发。

```go
package guide

import (
	"bytes"
	"context"

	"github.com/ProgramCX/GoQQBot/pkg/api"
	"github.com/ProgramCX/GoQQBot/pkg/message"
)

func uploadChart(op context.Context, client *api.Client, pngBytes []byte) (*message.ImageMaterial, error) {
	return client.UploadMarkdownImage(op, api.ImageUpload{
		Reader:      bytes.NewReader(pngBytes),
		Size:        int64(len(pngBytes)),
		Name:        "chart.png",
		ContentType: "image/png",
	})
}
```

`Reader` 由调用方提供，SDK 只在调用期间使用这个 `io.ReaderAt`。如果传入的是文件路径，SDK 会自行打开和关闭文件。高层接口会在返回前计算哈希、上传图片并确认结果。计算哈希时使用的缓冲区有大小上限。

业务服务和 Bot 可以用同一个 `*api.Client`，共用认证缓存。创建客户端后，用 `goqqrobot.WithAPIClient(client)` 把它传给 Bot。

如果需要复用素材，可以按业务键保存以下信息。

| 业务字段 | 来源及用途 |
| --- | --- |
| robot / AppID | 记录素材属于哪个机器人 |
| reportID 或其他业务键 | 将素材与业务对象关联 |
| imageID | `ImageMaterial.ID`，查询和删除素材时使用的 ID |
| URL | `ImageMaterial.URL`，完整 Markdown 素材引用 |
| width / height | 图片的显示宽高，可选填，由应用自行保存 |

素材过期后，如需继续使用，请按需重新生成图片、上传并更新对应记录，及时清理失效记录。

## 完整 API

高层方法适合一次完成上传。需要分步控制时，可调用对应阶段的方法。

| Client 方法 | 对应操作 |
| --- | --- |
| `PrepareMarkdownImage(ctx, metadata)` | `POST /v2/media-images/prepare` |
| `PutMarkdownImage(ctx, plan, file)` | 通过 PUT 请求将图片的二进制数据上传到预签名 URL |
| `CompleteMarkdownImage(ctx, input)` | `POST /v2/media-images/complete` |
| `ListMarkdownImages(ctx, cursor)` | 调用 `GET /v2/media-images` 获取一页图片素材 |
| `DeleteMarkdownImage(ctx, imageID)` | `DELETE /v2/media-images/{image_id}/delete` |
| `UploadMarkdownImage(ctx, file)` | 依次计算哈希、准备上传、发送 PUT 请求并确认上传结果 |
| `UploadMarkdownImageFile(ctx, path)` | 打开文件，完成上述上传步骤后关闭文件 |

## 手工组合准备、PUT 与确认

需要独立管理上传阶段时，可组合三个底层方法。下面的代码使用一份内容固定的 PNG 数据。三个步骤使用相同的文件名、大小、MIME 和数据。

```go
package guide

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha1"
	"encoding/hex"
	"fmt"

	"github.com/ProgramCX/GoQQBot/pkg/api"
	"github.com/ProgramCX/GoQQBot/pkg/message"
)

func uploadChartInSteps(op context.Context, client *api.Client, pngBytes []byte) (*message.ImageMaterial, error) {
	md5Sum := md5.Sum(pngBytes)
	sha1Sum := sha1.Sum(pngBytes)
	file := api.ImageUpload{
		Reader:      bytes.NewReader(pngBytes),
		Size:        int64(len(pngBytes)),
		Name:        "chart.png",
		ContentType: "image/png",
	}
	digest := hex.EncodeToString(md5Sum[:])
	plan, err := client.PrepareMarkdownImage(op, message.ImagePrepareRequest{
		FileName:    file.Name,
		FileSize:    uint64(file.Size),
		ContentType: file.ContentType,
		MD5:         digest,
		SHA1:        hex.EncodeToString(sha1Sum[:]),
	})
	if err != nil {
		return nil, err
	}
	etag, err := client.PutMarkdownImage(op, *plan, file)
	if err != nil {
		return nil, err
	}
	if etag != digest {
		return nil, fmt.Errorf("图片上传 ETag 与原始文件 MD5 不一致")
	}
	return client.CompleteMarkdownImage(op, message.ImageCompleteRequest{
		UploadID: plan.UploadID,
		MD5:      etag,
	})
}
```

Prepare 的 `FileSize` 使用 JSON 数字。普通富媒体预上传则使用十进制字符串。`MD5` 是 32 位十六进制（128 位 ÷ 4）。`SHA1` 是 40 位十六进制（160 位 ÷ 4）。

`PutMarkdownImage` 返回去掉外围引号的 ETag MD5。Complete 使用该值。

## 分页查询

`ListMarkdownImages(op, "")` 取首页并返回 `ImageMaterialPage`。SDK 每次请求一页并编码游标。`NextCursor` 为空表示末页。

下面的函数最多读取 `maxPages` 页。业务可使用返回的游标继续加载。

```go
package guide

import (
	"context"
	"fmt"

	"github.com/ProgramCX/GoQQBot/pkg/api"
	"github.com/ProgramCX/GoQQBot/pkg/message"
)

func listImages(op context.Context, client *api.Client, cursor string, maxPages int) ([]message.ImageMaterial, string, error) {
	if maxPages < 1 {
		return nil, cursor, fmt.Errorf("maxPages 必须为正数")
	}
	var images []message.ImageMaterial
	for i := 0; i < maxPages; i++ {
		page, err := client.ListMarkdownImages(op, cursor)
		if err != nil {
			return images, cursor, err
		}
		images = append(images, page.Images...)
		cursor = page.NextCursor
		if cursor == "" {
			break
		}
	}
	return images, cursor, nil
}
```

`Total` 是 `uint64`。`CreatedAt` 和 `ExpiresAt` 是以 Unix 秒表示的 `int64`。SDK 接受 JSON 数字和十进制字符串，无需经过浮点转换。

## 删除素材

确认不再使用某项素材后，传入它的素材 ID 即可删除。

```go
package guide

import (
	"context"

	"github.com/ProgramCX/GoQQBot/pkg/api"
	"github.com/ProgramCX/GoQQBot/pkg/message"
)

func deleteSelectedImage(op context.Context, client *api.Client, image message.ImageMaterial) error {
	return client.DeleteMarkdownImage(op, image.ID)
}
```

应用结合自身存储事务，决定何时删除业务记录或标记失效。

## 显示尺寸及手机端排查

调用高层上传方法时，SDK 可读取 JPEG、PNG 和 GIF 图片头中的宽高。SDK 用 Width 和 Height 构造带尺寸的 Markdown 图片语法。

WebP、列表结果或数据库恢复的记录可能没有尺寸。可以显式调用 `image.WithDimensions(width, height).Markdown("说明")`。`WithDimensions` 返回独立副本。

手机仅显示替代文本（alt text）时，先检查新消息，再删除素材。

- 核对实际图片尺寸。
- 核对手机 QQ 版本。
- 核对平台转存结果，并与电脑端对比。

## 大小、配额与有效期

按官方配额及服务端返回的有效期管理素材。

| 项目 | QQ 的限制和 SDK 的处理方式 |
| --- | --- |
| 单图大小 | QQ 规定每张图片不得超过 10 MB。SDK 按 10 MiB（10 × 1024 × 1024 = 10485760 字节）校验，平台最终判定 |
| 格式 | PNG、JPEG、GIF、WebP。扩展名与 MIME 要一致，SDK 不转码 |
| 数量 | QQ 目前默认允许每个机器人保存一百张图片，主动删除素材可释放额度 |
| 上传任务 | Prepare 的 UploadID 四小时有效 |
| 预签名地址 | 有效期由返回的 ExpiresIn 指定 |
| 图片素材 | 自最后一次消息成功引用起，连续九十天未使用则过期 |

`TTL` 是以秒计的滑动窗口。查询结果的 `ExpiresAt` 是服务器给出的当前到期时间。

用 `errors.Is(err, api.ErrInvalidImageMaterial)` 判断本地错误。用 `errors.As` 提取平台错误 `*api.APIError`，见[错误处理](../../logging/errors.md)。

## 注意事项

- 素材接口返回 `qqbot-media://image/v1/...`。普通富媒体的 `file_info` 无法代替素材引用。
- 请直接使用 QQ 返回的完整素材 URL。PreviewURL 仅供临时预览。
- `Reader` 中的数据在调用期间要保持稳定。SDK 不关闭借用的读取器。
- 高层接口同步上传文件。即使文件名或 MD5 相同，再次调用也会重新上传。要复用素材，请保存上传结果，不再需要时再手动删除。
- PUT 使用与 Prepare 一致的 Content-Type。请求不带机器人认证或 Cookie，也不跟随重定向。
- 如果 Prepare 或 Complete 同时返回了结果和错误（err 不为 nil），说明 HTTP 请求已成功，但响应无法正常使用。QQ 可能已经创建了上传任务或素材。
- 此时高层方法会直接返回。分步上传时，请保存当前进度并向 QQ 核对结果。SDK 不会自动重试上传。
- Raw、PresignedURL 和 PreviewURL 可能含临时鉴权信息。整体写入日志会暴露这些字段。
- SDK 会限制自动翻页的范围。整数非法、`Total` 为负或数值溢出时，SDK 返回错误。
- 删除接口使用素材 ID，URL 和消息 ID 不适用。素材删除后，新消息无法引用。已发送消息的转存副本不受此删除接口影响。
- 如果素材 ID 不存在，删除方法会返回 QQ 的原始错误。
- 显式宽高均需为正，错误在 `MarkdownText` 或 `Build` 时返回。两个尺寸均为零时输出无尺寸语法。
- SDK 用图片宽高生成 Markdown。素材接口可能不返回这些数据，需要复用时请一并保存。
- 素材的到期时间会变化，请勿一直用首次上传返回的 TTL 在本地倒计时。素材只供所属机器人使用。

## 另请参阅

[普通富媒体上传](rich-media/README.md) · [Markdown 消息](types/markdown.md) · [按钮组合](interactions/buttons.md) · [QQ 官方：素材管理](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/material-management.html)
