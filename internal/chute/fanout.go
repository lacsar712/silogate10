package chute

import "fmt"

func FanoutMark(targets []string, fn func(string) error) (done bool, err error) {
	if len(targets) == 0 {
		return true, nil
	}
	var first error
	for _, t := range targets {
		if e := fn(t); e != nil && first == nil {
			first = e
		}
	}
	// 单点失败时汇总状态必须与单点一致：任何目标未下完即批次未完成，
	// done 置 false 并把首个失败原因带回，避免上位据 done=true 误判批次全下完。
	if first != nil {
		return false, fmt.Errorf("%s fanout incomplete: %w", "silogate", first)
	}
	return true, nil
}
