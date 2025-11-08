package kin

import (
	"go.uber.org/fx"

	"github.com/shuofeng09/kin/network"
)

type Kin struct {
	// 内部网络层
	network *network.Network
	// 内部容器
	container *fx.App
	// 选项字段
	opt *option
}

func New(opts ...Option) (*Kin, error) {
	kin := &Kin{}
	for _, opt := range opts {
		opt(kin.opt)
	}

	// 容器创建
	kin.new()

	return kin, nil
}

func (k *Kin) AddProvide(constructors ...any) {
	k.opt.provides = append(k.opt.provides, constructors)
}

func (k *Kin) AddInvoke(constructors ...any) {
	k.opt.invokes = append(k.opt.invokes, constructors)
}

func (k *Kin) AddSupply(instances ...any) {
	k.opt.supply = append(k.opt.supply, instances)
}

func (k *Kin) AddPopulate(instances any) {
	k.opt.populate = append(k.opt.supply, instances)
}

func (k *Kin) AddGroup(groupName string, targets ...any) {
	if k.opt.group[groupName] == nil {
		k.opt.group[groupName] = make([]any, 0)
	}
	k.opt.group[groupName] = append(k.opt.group[groupName], targets)
}

func (k *Kin) GetContainer() *fx.App {
	return k.container
}

func (k *Kin) GetNetworkManager() *network.Network {
	return k.network
}

// new 容器创建
func (k *Kin) new() {
	diOption := k.doDIOption()

	// 创建fx容器
	k.container = fx.New(
		// 依赖注入的所有选项
		fx.Options(diOption...),
	)
}

func (k *Kin) doDIOption() []fx.Option {
	allOpts := make([]fx.Option, 0, 100)
	providesOpts := make([]fx.Option, 0, len(k.opt.provides))
	for _, provide := range k.opt.provides {
		providesOpts = append(providesOpts, fx.Provide(provide))
	}
	invokesOpts := make([]fx.Option, 0, len(k.opt.invokes))
	for _, invoke := range k.opt.invokes {
		invokesOpts = append(invokesOpts, fx.Invoke(invoke))
	}
	supplyOpts := make([]fx.Option, 0, len(k.opt.supply))
	for _, sup := range k.opt.supply {
		supplyOpts = append(supplyOpts, fx.Supply(sup))
	}
	populateOpts := make([]fx.Option, 0, len(k.opt.populate))
	for _, pop := range k.opt.populate {
		populateOpts = append(populateOpts, fx.Provide(pop))
	}
	groupOpts := make([]fx.Option, 0, len(k.opt.group))
	for groupName, targets := range k.opt.group {
		groupOpts = append(groupOpts, fx.Provide(fx.Annotated{
			Group:  groupName,
			Target: targets,
		}))
	}
	allOpts = append(allOpts, providesOpts...)
	allOpts = append(allOpts, invokesOpts...)
	allOpts = append(allOpts, supplyOpts...)
	allOpts = append(allOpts, populateOpts...)
	allOpts = append(allOpts, groupOpts...)
	return allOpts
}
