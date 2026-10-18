/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package traffic

import "math"

func saturatedMultiply(amount, multiplier int64) int64 {
	if amount <= 0 || multiplier <= 0 {
		return 0
	}
	if amount > math.MaxInt64/multiplier {
		return math.MaxInt64
	}
	return amount * multiplier
}

func saturatedAdd(amount, increment int64) int64 {
	if increment > math.MaxInt64-amount {
		return math.MaxInt64
	}
	return amount + increment
}

func percentage(amount int64, percent uint32) int64 {
	return amount/100*int64(percent) + amount%100*int64(percent)/100
}
