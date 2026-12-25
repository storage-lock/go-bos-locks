package bos_locks

import (
	"context"
	"fmt"

	"github.com/baidubce/bce-sdk-go/services/bos"
	bos_storage "github.com/storage-lock/go-bos-storage"
	storage_lock "github.com/storage-lock/go-storage-lock"
	storage_lock_factory "github.com/storage-lock/go-storage-lock-factory"
)

// 本文件补齐 T4 审查发现的透传缺口：bos-locks 之前只能靠包级
// SetDefaultTimeProvider 换时间源，无法按工厂实例指定 KeyPrefix 或显式覆盖
// TimeProvider。
//
// 注意：工厂按 client 指针单例缓存，第一次初始化后 storageOptions 不再生效；
// 想换参数请先 ShutdownAllFactories 再重建。

// GetBOSLockFactoryByClientWithStorageOptions 与 GetBOSLockFactoryByClient 相同，
// 可额外指定底层 BOSStorageOptions。storageOptions 为 nil 时等价于旧入口。
//
// storageOptions 的 ConnectionManager 会被强制替换为「复用入参 client」的连接管理器，
// BucketName 为空时填 bucketName；其余字段按调用方传入的值生效。
func GetBOSLockFactoryByClientWithStorageOptions(ctx context.Context, client *bos.Client, bucketName string, storageOptions *bos_storage.BOSStorageOptions) (*storage_lock_factory.StorageLockFactory[*bos.Client], error) {
	if storageOptions == nil {
		return GetBOSLockFactoryByClient(ctx, client, bucketName)
	}
	if client == nil {
		return nil, fmt.Errorf("client can not nil")
	}
	return bosClientBeanFactory.GetOrInit(ctx, client, func(ctx context.Context) (*storage_lock_factory.StorageLockFactory[*bos.Client], error) {
		cm := bos_storage.NewBOSConnectionManagerFromClient(client)
		storageOptions.SetConnectionManager(cm)
		if storageOptions.BucketName == "" {
			storageOptions.SetBucketName(bucketName)
		}
		storage, err := newBOSStorage(ctx, storageOptions)
		if err != nil {
			return nil, err
		}
		return storage_lock_factory.NewStorageLockFactory[*bos.Client](storage, nil), nil
	})
}

// NewBOSLockByClientWithStorageOptions 从已有 BOS Client + 底层 Storage 选项 + 锁选项创建锁。
func NewBOSLockByClientWithStorageOptions(ctx context.Context, client *bos.Client, bucketName string, lockId string, storageOptions *bos_storage.BOSStorageOptions, options *storage_lock.StorageLockOptions) (*storage_lock.StorageLock, error) {
	factory, err := GetBOSLockFactoryByClientWithStorageOptions(ctx, client, bucketName, storageOptions)
	if err != nil {
		return nil, err
	}
	if options == nil {
		return factory.CreateLock(lockId)
	}
	if options.LockId == "" {
		options.LockId = lockId
	}
	return factory.CreateLockWithOptions(options)
}
