package sprint;

import java.util.List;
import java.util.Optional;

public class NumberProcessor {
    public Optional<Integer> processNumbers(List<Integer> Numbers) {
        return Numbers.stream()
                                .filter(n -> n > 10)
                                .reduce(Math::multiplyExact);
    }
}