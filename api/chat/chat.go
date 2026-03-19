// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package chat

import (
	"context"

	"SuperBizAgent/api/chat/v1"
)
//控制器结构体，里面包含控制器函数
//1.它有一堆handler函数组成，每个handler函数都对应了一个接口调用
//好处在于如果这些接口都需要同样一些服务的话，当每一个函数分开写的时候，每次都需要重复创建对象开销，以结构体写法，只需要创建一次公用的依赖对象。
type IChatV1 interface {
	Chat(ctx context.Context, req *v1.ChatReq) (res *v1.ChatRes, err error)
	ChatStream(ctx context.Context, req *v1.ChatStreamReq) (res *v1.ChatStreamRes, err error)
	FileUpload(ctx context.Context, req *v1.FileUploadReq) (res *v1.FileUploadRes, err error)
	AIOps(ctx context.Context, req *v1.AIOpsReq) (res *v1.AIOpsRes, err error)
}
