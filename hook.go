package hook

type Handler[T any] interface {
	Handle(e *Event[T]) error
}

type HandlerFunc[T any] func(e *Event[T]) error

func (f HandlerFunc[T]) Handle(e *Event[T]) error {
	return f(e)
}

type Event[T any] struct {
	Data T

	handlers     []Handler[T]
	handlerIndex int
}

func (e *Event[T]) Next() error {
	e.handlerIndex++
	if e.handlerIndex < len(e.handlers) {
		return e.handlers[e.handlerIndex].Handle(e)
	}
	return nil
}

type Hook[T any] struct {
	handlers []Handler[T]
}

func (h *Hook[T]) Add(fn HandlerFunc[T]) {
	if fn == nil {
		return
	}
	h.handlers = append(h.handlers, fn)
}

func (h *Hook[T]) AddHandler(handler Handler[T]) {
	if handler == nil {
		return
	}
	h.handlers = append(h.handlers, handler)
}

func (h *Hook[T]) Trigger(data T) error {
	event := &Event[T]{
		Data:         data,
		handlers:     h.handlers,
		handlerIndex: -1,
	}
	return event.Next()
}

type Adder[T any] interface {
	Add(fn HandlerFunc[T])
}

type HandlerAdder[T any] interface {
	AddHandler(handler Handler[T])
}

type Register[T any] interface {
	Add(fn HandlerFunc[T])
	AddHandler(handler Handler[T])
}
