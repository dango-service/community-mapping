package mapping

import (
	"strconv"
	"strings"
)

// ValidateVolumeMap ensures volume data is coherent, sequential, starts at Vol 1, and strictly increases.
// Requires Vol 1 to end at chapter >= 2 (default rule for serialized comics).
func ValidateVolumeMap(vols VolumeMap) bool {
	return validateVolumeMapMinV1(vols, 2)
}

// ValidateVolumeMapForType allows Vol 1 to end at chapter >= 1 for novels and oneshots,
// while keeping the stricter >= 2 threshold for serialized comics.
func ValidateVolumeMapForType(vols VolumeMap, entryType string) bool {
	t := strings.ToLower(strings.TrimSpace(entryType))
	if t == "novel" || t == "oneshot" {
		return validateVolumeMapMinV1(vols, 1)
	}
	return validateVolumeMapMinV1(vols, 2)
}

func validateVolumeMapMinV1(vols VolumeMap, minV1 int) bool {
	if len(vols) == 0 {
		return false
	}

	v1, ok := vols["1"]
	if !ok || v1 < minV1 {
		return false
	}

	prevCh := v1
	for i := 2; i <= len(vols); i++ {
		ch, exists := vols[strconv.Itoa(i)]
		if !exists {
			return false
		}
		if ch <= prevCh {
			return false
		}
		prevCh = ch
	}

	return true
}

// PruneOngoingVolumes strips the highest volume number from an ongoing series,
// because without a subsequent (N+1) volume or completion confirmation,
// we cannot guarantee whether the highest volume has finished or is still serializing.
func PruneOngoingVolumes(vols VolumeMap, isOngoing bool) VolumeMap {
	if !isOngoing || len(vols) == 0 {
		return vols
	}

	maxVol := 0
	for k := range vols {
		v, err := strconv.Atoi(k)
		if err == nil && v > maxVol {
			maxVol = v
		}
	}

	if maxVol <= 0 {
		return vols
	}

	pruned := make(VolumeMap)
	for k, v := range vols {
		vNum, err := strconv.Atoi(k)
		if err == nil && vNum != maxVol {
			pruned[k] = v
		}
	}

	if !ValidateVolumeMap(pruned) {
		return nil
	}

	return pruned
}
