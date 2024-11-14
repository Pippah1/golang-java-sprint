package sprint;

import java.util.List;
import java.util.Optional;

public class NumberProcessor {
    public Optional<Long> processNumbers(List<Integer> numbers) {
        return numbers.stream()
                                .filter(n -> n >= 10)
                                .map(Long::valueOf)
                                .reduce(Math::multiplyExact);
    }
}