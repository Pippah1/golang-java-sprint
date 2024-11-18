package sprint;

import java.util.Arrays;

public class AnagramChecker {
    public static boolean areAnagrams(String first, String second) {
        first = first.toLowerCase();
        second = second.toLowerCase();

        char[] a1 = first.toCharArray();
        char[] a2 = second.toCharArray();

        Arrays.sort(a1);
        Arrays.sort(a2);

        if (a1.equals(a2)) {
            return true;
        }

        return false;
    }
}
