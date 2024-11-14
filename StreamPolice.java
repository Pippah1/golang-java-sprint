package sprint;

import java.util.List;
import java.util.stream.Collectors;



public class StreamPolice {
    public List<Integer> processNumbers(List<Integer> numbers) {
        List<Integer> result = numbers.stream()
                                                    .filter(n -> n % 5 == 0)
                                                    .collect(Collectors.toList());
        return result;
    }
}
