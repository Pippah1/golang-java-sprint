package sprint.JavaTasks;

import java.util.List;
import java.util.stream.Collectors;


public class StringToIntConverter {
    public List<Integer> convertStringListToIntList(List<String> nums) {
        List<Integer> result = nums.stream()
                                            .map(Integer::parseInt)
                                            .collect(Collectors.toList());
        return result;
    }
}
