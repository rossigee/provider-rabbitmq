package queue

import (
	"context"
	"testing"

	"github.com/pkg/errors"
	bindingv1beta1 "github.com/rossigee/provider-rabbitmq/apis/binding/v1beta1"
	exchangev1beta1 "github.com/rossigee/provider-rabbitmq/apis/exchange/v1beta1"
	permissionv1beta1 "github.com/rossigee/provider-rabbitmq/apis/permission/v1beta1"
	queuev1beta1 "github.com/rossigee/provider-rabbitmq/apis/queue/v1beta1"
	userv1beta1 "github.com/rossigee/provider-rabbitmq/apis/user/v1beta1"
	vhostv1beta1 "github.com/rossigee/provider-rabbitmq/apis/vhost/v1beta1"
	"github.com/rossigee/provider-rabbitmq/internal/clients"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type noopClient struct{}

func (*noopClient) GetVhost(_ context.Context, _ string) (*vhostv1beta1.VhostObservation, error) {
	return nil, nil
}
func (*noopClient) CreateVhost(_ context.Context, _ *vhostv1beta1.VhostParameters) (*vhostv1beta1.VhostObservation, error) {
	return nil, nil
}
func (*noopClient) DeleteVhost(_ context.Context, _ string) error { return nil }
func (*noopClient) GetExchange(_ context.Context, _, _ string) (*exchangev1beta1.ExchangeObservation, error) {
	return nil, nil
}
func (*noopClient) CreateExchange(_ context.Context, _ *exchangev1beta1.ExchangeParameters) (*exchangev1beta1.ExchangeObservation, error) {
	return nil, nil
}
func (*noopClient) DeleteExchange(_ context.Context, _, _ string) error { return nil }
func (*noopClient) GetQueue(_ context.Context, _, _ string) (*queuev1beta1.QueueObservation, error) {
	return nil, nil
}
func (*noopClient) CreateQueue(_ context.Context, _ *queuev1beta1.QueueParameters) (*queuev1beta1.QueueObservation, error) {
	return nil, nil
}
func (*noopClient) DeleteQueue(_ context.Context, _, _ string) error { return nil }
func (*noopClient) GetBinding(_ context.Context, _, _, _, _, _ string) (*bindingv1beta1.BindingObservation, error) {
	return nil, nil
}
func (*noopClient) CreateBinding(_ context.Context, _ *bindingv1beta1.BindingParameters) (*bindingv1beta1.BindingObservation, error) {
	return nil, nil
}
func (*noopClient) DeleteBinding(_ context.Context, _, _, _, _, _ string) error { return nil }
func (*noopClient) GetUser(_ context.Context, _ string) (*userv1beta1.UserObservation, error) {
	return nil, nil
}
func (*noopClient) CreateUser(_ context.Context, _ *userv1beta1.UserParameters, _ string) (*userv1beta1.UserObservation, error) {
	return nil, nil
}
func (*noopClient) DeleteUser(_ context.Context, _ string) error { return nil }
func (*noopClient) GetPermission(_ context.Context, _, _ string) (*permissionv1beta1.PermissionObservation, error) {
	return nil, nil
}
func (*noopClient) SetPermission(_ context.Context, _ *permissionv1beta1.PermissionParameters) (*permissionv1beta1.PermissionObservation, error) {
	return nil, nil
}
func (*noopClient) DeletePermission(_ context.Context, _, _ string) error { return nil }

type queueStub struct {
	noopClient
	getQueue    func(context.Context, string, string) (*queuev1beta1.QueueObservation, error)
	createQueue func(context.Context, *queuev1beta1.QueueParameters) (*queuev1beta1.QueueObservation, error)
	deleteQueue func(context.Context, string, string) error
}

func (s *queueStub) GetQueue(ctx context.Context, name, vhost string) (*queuev1beta1.QueueObservation, error) {
	if s.getQueue != nil {
		return s.getQueue(ctx, name, vhost)
	}
	return s.noopClient.GetQueue(ctx, name, vhost)
}
func (s *queueStub) CreateQueue(ctx context.Context, p *queuev1beta1.QueueParameters) (*queuev1beta1.QueueObservation, error) {
	if s.createQueue != nil {
		return s.createQueue(ctx, p)
	}
	return s.noopClient.CreateQueue(ctx, p)
}
func (s *queueStub) DeleteQueue(ctx context.Context, name, vhost string) error {
	if s.deleteQueue != nil {
		return s.deleteQueue(ctx, name, vhost)
	}
	return s.noopClient.DeleteQueue(ctx, name, vhost)
}

var _ clients.Client = &queueStub{}

func newQueue(name, vhost string, durable bool) *queuev1beta1.Queue {
	return &queuev1beta1.Queue{
		Spec: queuev1beta1.QueueSpec{
			ForProvider: queuev1beta1.QueueParameters{
				Name:    name,
				VHost:   vhost,
				Durable: durable,
			},
		},
	}
}

func TestObserve_NotFound(t *testing.T) {
	e := &external{service: &queueStub{
		getQueue: func(_ context.Context, _, _ string) (*queuev1beta1.QueueObservation, error) {
			return nil, &clients.NotFoundError{}
		},
	}}
	obs, err := e.Observe(context.Background(), newQueue("q", "/", true))
	require.NoError(t, err)
	assert.False(t, obs.ResourceExists)
}

func TestObserve_UpToDate(t *testing.T) {
	e := &external{service: &queueStub{
		getQueue: func(_ context.Context, _, _ string) (*queuev1beta1.QueueObservation, error) {
			return &queuev1beta1.QueueObservation{Name: "q", VHost: "/", Durable: true}, nil
		},
	}}
	obs, err := e.Observe(context.Background(), newQueue("q", "/", true))
	require.NoError(t, err)
	assert.True(t, obs.ResourceExists)
	assert.True(t, obs.ResourceUpToDate)
}

func TestObserve_NotQueue(t *testing.T) {
	e := &external{service: &queueStub{}}
	_, err := e.Observe(context.Background(), &userv1beta1.User{})
	require.Error(t, err)
	assert.Equal(t, errNotQueue, err.Error())
}

func TestCreate_SetsExternalName(t *testing.T) {
	e := &external{service: &queueStub{
		createQueue: func(_ context.Context, p *queuev1beta1.QueueParameters) (*queuev1beta1.QueueObservation, error) {
			return &queuev1beta1.QueueObservation{Name: p.Name, VHost: p.VHost, Durable: p.Durable}, nil
		},
	}}
	cr := newQueue("orders", "/", true)
	_, err := e.Create(context.Background(), cr)
	require.NoError(t, err)
	assert.Equal(t, "orders", cr.GetAnnotations()["crossplane.io/external-name"])
}

func TestCreate_PropagatesError(t *testing.T) {
	e := &external{service: &queueStub{
		createQueue: func(_ context.Context, _ *queuev1beta1.QueueParameters) (*queuev1beta1.QueueObservation, error) {
			return nil, errors.New("boom")
		},
	}}
	_, err := e.Create(context.Background(), newQueue("q", "/", true))
	require.Error(t, err)
}
