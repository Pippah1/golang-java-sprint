package sprint

func ShiftBy(r rune, step int) rune {

    if r >= 'a' && r <= 'z' {
        return rune('a' + (int(r-'a')+step)%26)
    } else {
        return r
    }
