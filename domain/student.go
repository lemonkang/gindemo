package domain

// Student 是业务域对象，和持久化模型解耦。
type Student struct {
	ID    string
	Name  string
	Score float64
}
