package pkg

import (
	"context"
	"errors"

	"github.com/bluenviron/goroslib"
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

	for _, prop := range store.Properties {
		switch prop.Key {
		case "namespace":
			conf.Namespace = prop.Value
		case "node_name":
			conf.Name = prop.Value
		case "host":
			conf.Host = prop.Value
		case "master_address":
			conf.MasterAddress = prop.Value
		}
	}
	return
}
