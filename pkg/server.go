package pkg

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/bluenviron/goroslib"
	"github.com/bluenviron/goroslib/pkg/msg"

	"github.com/linuxsuren/api-testing/pkg/extension"
	"github.com/linuxsuren/api-testing/pkg/server"
	"github.com/linuxsuren/api-testing/pkg/testing/remote"
	"github.com/linuxsuren/api-testing/pkg/version"
)

type stringMsg struct {
	msg.Package `ros:"std_msgs"`
	msg.Name    `ros:"String"`
	Data        string
}

type remoteserver struct {
	remote.UnimplementedLoaderServer
	mu    sync.Mutex
	nodes map[string]*goroslib.Node
}

func NewRemoteServer() remote.LoaderServer {
	return &remoteserver{
		nodes: make(map[string]*goroslib.Node),
	}
}

func (s *remoteserver) getOrCreateNode(ctx context.Context) (*goroslib.Node, error) {
	store := remote.GetStoreFromContext(ctx)
	if store == nil {
		return nil, fmt.Errorf("no ROS store configuration found")
	}

	key := store.URL
	if key == "" {
		key = "default"
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if node, ok := s.nodes[key]; ok {
		return node, nil
	}

	conf, err := getNodeConfig(ctx)
	if err != nil {
		return nil, err
	}

	node, err := goroslib.NewNode(conf)
	if err != nil {
		return nil, err
	}

	s.nodes[key] = node
	return node, nil
}

func (s *remoteserver) ListTestSuite(ctx context.Context, _ *server.Empty) (suites *remote.TestSuites, err error) {
	return
}
func (s *remoteserver) CreateTestSuite(ctx context.Context, testSuite *remote.TestSuite) (reply *server.Empty, err error) {
	return
}
func (s *remoteserver) GetTestSuite(ctx context.Context, suite *remote.TestSuite) (reply *remote.TestSuite, err error) {
	return
}
func (s *remoteserver) UpdateTestSuite(ctx context.Context, suite *remote.TestSuite) (reply *remote.TestSuite, err error) {
	return
}
func (s *remoteserver) DeleteTestSuite(ctx context.Context, suite *remote.TestSuite) (reply *server.Empty, err error) {
	return
}
func (s *remoteserver) ListTestCases(ctx context.Context, suite *remote.TestSuite) (reply *server.TestCases, err error) {
	return
}
func (s *remoteserver) CreateTestCase(ctx context.Context, testcase *server.TestCase) (reply *server.Empty, err error) {
	return
}
func (s *remoteserver) GetTestCase(ctx context.Context, input *server.TestCase) (reply *server.TestCase, err error) {
	return
}
func (s *remoteserver) UpdateTestCase(ctx context.Context, testcase *server.TestCase) (reply *server.TestCase, err error) {
	return
}
func (s *remoteserver) DeleteTestCase(ctx context.Context, testcase *server.TestCase) (reply *server.Empty, err error) {
	return
}
func (s *remoteserver) Verify(ctx context.Context, in *server.Empty) (reply *server.ExtensionStatus, err error) {
	reply = &server.ExtensionStatus{
		Version: version.GetVersion(),
		Ready:   true,
	}
	return
}
func (s *remoteserver) PProf(ctx context.Context, in *server.PProfRequest) (data *server.PProfData, err error) {
	log.Println("pprof", in.Name)

	data = &server.PProfData{
		Data: extension.LoadPProf(in.Name),
	}
	return
}

func (s *remoteserver) Query(ctx context.Context, query *server.DataQuery) (result *server.DataQueryResult, err error) {
	topic := query.Sql
	if topic == "" {
		err = fmt.Errorf("topic name is required in query.sql")
		return
	}

	node, err := s.getOrCreateNode(ctx)
	if err != nil {
		return
	}

	result = &server.DataQueryResult{}

	if query.Key != "" {
		pub, pubErr := goroslib.NewPublisher(goroslib.PublisherConf{
			Node:  node,
			Topic: topic,
			Msg:   &stringMsg{},
		})
		if pubErr != nil {
			err = pubErr
			return
		}
		defer pub.Close()

		writeErr := pub.Write(&stringMsg{Data: query.Key})
		if writeErr != nil {
			err = writeErr
			return
		}

		result.Data = append(result.Data, &server.Pair{
			Key:   topic,
			Value: fmt.Sprintf("published: %s", query.Key),
		})
		return
	}

	msgChan := make(chan string, 100)
	sub, subErr := goroslib.NewSubscriber(goroslib.SubscriberConf{
		Node:  node,
		Topic: topic,
		Callback: func(m *stringMsg) {
			select {
			case msgChan <- m.Data:
			default:
			}
		},
	})
	if subErr != nil {
		err = subErr
		return
	}
	defer sub.Close()

	timeout := 5 * time.Second
	limit := int(query.Limit)
	if limit <= 0 {
		limit = 10
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	for i := int64(0); i < int64(limit); i++ {
		select {
		case data := <-msgChan:
			result.Data = append(result.Data, &server.Pair{
				Key:   topic,
				Value: data,
			})
		case <-timer.C:
			return
		case <-ctx.Done():
			return
		}
	}
	return
}
