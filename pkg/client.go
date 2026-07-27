package pkg

import (
	"context"
	"errors"

	"github.com/aler9/goroslib"
	"github.com/linuxsuren/api-testing/pkg/testing/remote"
)

func getNodeConfig(ctx context.Context) (conf goroslib.NodeConf, err error) {
	store := remote.GetStoreFromContext(ctx)
	if store == nil {
		err = errors.New("no ROS store configuration found")
		return
	}

	conf = goroslib.NodeConf{
		Name: "atest-store-ros",
	}

	if store.URL != "" {
		conf.MasterAddress = store.URL
	}
	if store.Username != "" {
		conf.Namespace = store.Username
	}

	for key, val := range store.Properties {
		switch key {
		case "namespace":
			conf.Namespace = val
		case "node_name":
			conf.Name = val
		case "host":
			conf.Host = val
		case "master_address":
			conf.MasterAddress = val
		}
	}
	return
}
