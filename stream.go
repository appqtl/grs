package grs

// subscription

type Subscription interface {
	Pull()
	Cancel()
}

// producer

type Producer[T any] interface {
	Subscribe(Subscriber[T])
}

type ProducerFunc[T any] func() (T, error)

func (f ProducerFunc[T]) Subscribe(sub Subscriber[T]) {

}

// subscriber

type Subscriber[T any] interface {
	OnSubscribe(Subscription)
	OnPush(T)
	OnError(error)
	OnComplete()
}

// processor

type Processor[T, K any] interface {
	Producer[T]
	Subscriber[K]
}
