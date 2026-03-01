package escpos

func Cut(mode CutMode) Cmd {
	if mode != CutFull && mode != CutPartial && mode != CutFeedFull && mode != CutFeedPartial {
		mode = CutFull
	}

	return Cmd{GS, 'V', byte(mode)}
}

func CutWithFeed(mode CutMode, feed int) Cmd {
	if mode != CutFeedFull && mode != CutFeedPartial {
		if mode == CutPartial {
			mode = CutFeedPartial
		} else {
			mode = CutFeedFull
		}
	}

	return Cmd{GS, 'V', byte(mode), clampByte(feed)}
}

func CutAndFeed(mode CutMode, feed int) Cmd {
	return CutWithFeed(mode, feed)
}

func FullCut() Cmd {
	return Cut(CutFull)
}

func PartialCut() Cmd {
	return Cut(CutPartial)
}

func FeedAndFullCut(feed int) Cmd {
	return CutWithFeed(CutFeedFull, feed)
}

func FeedAndPartialCut(feed int) Cmd {
	return CutWithFeed(CutFeedPartial, feed)
}
