package config

import (
	"context"
	"sync/atomic"

	"github.com/lxt1045/utils/etcd"
	"github.com/lxt1045/utils/log"
	etcdcli "go.etcd.io/etcd/client/v3"
)

// etcd 自动更新
func EtcdWatch[T any](ctx context.Context, conf T, etcdPath string, cli *etcdcli.Client, cancel context.CancelFunc) (pConf *atomic.Pointer[T], err error) {
	pConf = &atomic.Pointer[T]{}
	pConf.Store(&conf)
	if cli == nil {
		return
	}
	ch := make(chan bool, 1)
	err = etcd.Watch(ctx, cli, cancel, func(t etcd.BackupType, d etcd.EventData) {
		defer func() {
			select {
			case ch <- true:
			default:
			}
		}()
		if d.Key != etcdPath || d.EvType == etcd.TypeDelete || len(d.Value) == 0 {
			return
		}
		conf0 := conf
		err = Unmarshal([]byte(d.Value), &conf0)
		if err != nil {
			log.Ctx(ctx).Error().Caller().Err(err).Msg("InitWithEtcd Watch got error")
			return
		}
		log.Ctx(ctx).Info().Caller().Err(err).Msg("InitWithEtcd Watch got new")
		pConf.Store(&conf0)
	}, etcdPath)
	if err != nil {
		return
	}
	<-ch
	return
}
