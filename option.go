package kin

type option struct {
	// invokes 需要被构造的方法
	invokes []any
	// provides 构造方法
	provides []any
	// supply provide的特殊用法，直接提供对象，而不是构造方法
	supply []any
	// populate 提供容器中的对象注入到输入的结构体指针
	populate []any
	//group provide特殊操作，设置群组用于slice注入
	group map[string][]any
}

type Option func(*option)
