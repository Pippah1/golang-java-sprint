package sprint;

public class CharCounter {
    public int countOccurrences(String input, char target) {
        int count = 0;
        toUpperCase (input);
        toUpperCase (target);
        for (int i = 0; i < input.length(); i++) {
            if (input.charAt(i) == target) {
                count++;
            }
        }
        return count;
    }
}