package sprint.JavaTasks;

public class CharCounter {
    public int countOccurrences(String input, char target) {
        int count = 0;
        String lowInput = input.toLowerCase();
        
        for (int i = 0; i < lowInput.length(); i++) {
            if (lowInput.charAt(i) == Character.toLowerCase(target)) {
                count++;
            }
        }
        return count;
    }
}