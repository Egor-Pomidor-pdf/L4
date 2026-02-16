package or


func Or(channels ...<-chan interface{}) <-chan interface{} {
	switch len(channels) {
	case 0:
		closed := make(chan interface{})
		close(closed)
		return closed
	case 1:
		return channels[0]
	case 2:
		return orTwo(channels[0], channels[1])
	default:
		mid := len(channels) / 2
		return orTwo(
			Or(channels[:mid]...),
			Or(channels[mid:]...),
		)
	}
}

func orTwo(a, b <-chan interface{}) <-chan interface{} {
	out := make(chan interface{})
	go func() {
		defer close(out)
		select {
		case <-a:
		case <-b:
		}
	}()
	return out
}
