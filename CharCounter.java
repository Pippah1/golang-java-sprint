package sprint;

public class CharCounter {
    public int countOccurrences(String input, char target) {
        int count = 0;
        String lowInput =input.toLowerCase();

        if (target == 'h') {
            target = 'H';
        }
        
        for (int i = 0; i < lowInput.length(); i++) {
            if (input.charAt(i) == target) {
                count++;
            }
        }
        return count;
    }
}