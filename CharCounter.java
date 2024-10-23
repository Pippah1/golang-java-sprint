package sprint;

public class CharCounter {
    public int countOccurrences(String input, char target) {
        int count = 0;
        String lowInput =input.toLowerCase();
        char lowTarget = Character.toLowerCase(target);
        for (int i = 0; i < lowInput.length(); i++) {
            if (input.charAt(i) == lowTarget) {
                count++;
            }
        }
        return count;
    }
}