package sprint;

import java.util.List;
import java.util.Map;
import java.util.TreeMap;
import java.util.stream.Collectors;

public class WordLengthAnalyzer {
    public Map<Integer, Integer> analyzeWordLengths(List<String> words) {



        final Map<Integer, Integer> lengthAndCount = words.stream()
                                                                        .collect(Collectors.groupingBy(String::length, TreeMap::new, Collectors.collectingAndThen(Collectors.counting(), Long::intValue)));
        return lengthAndCount;
        
    }
}
