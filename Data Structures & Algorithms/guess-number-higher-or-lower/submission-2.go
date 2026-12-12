/** 
 * Forward declaration of guess API.
 * @param  num   your guess
 * @return 	     -1 if num is higher than the picked number
 *			      1 if num is lower than the picked number
 *               otherwise return 0
 * func guess(num int) int;
 */

func guessNumber(n int) int {
    l, r := 1, n
	for l <= r { 
		m := l + (r - l)/2
		gs := guess(m)
		if gs == 0 { 
			return m
		}

		if gs == -1 { 
			r = m - 1
		} else { 
			l = m + 1
		}
	}

	return 0
}
