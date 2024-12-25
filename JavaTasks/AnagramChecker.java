package sprint.JavaTasks;

import java.util.Arrays;

public class AnagramChecker {
    public static boolean areAnagrams(String first, String second) {
        first = first.toLowerCase();
        second = second.toLowerCase();

        char[] a1 = first.toCharArray();
        char[] a2 = second.toCharArray();

        Arrays.sort(a1);
        Arrays.sort(a2);

        return Arrays.equals(a1, a2);
    }
}
