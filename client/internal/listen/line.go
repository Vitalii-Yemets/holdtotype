package listen

type Line struct {
	Plain bool
	Whole bool
	Names []string
	More  int
	Mic   bool
}

func Parts(whole bool, names []string, mic bool) Line {
	if whole {
		if !mic {
			return Line{Plain: true}
		}
		return Line{Whole: true, Mic: true}
	}
	l := Line{Mic: mic}
	switch n := len(names); {
	case n == 0:
	case n <= 2:
		l.Names = append([]string(nil), names...)
	default:
		l.Names = []string{names[0]}
		l.More = n - 1
	}
	return l
}
