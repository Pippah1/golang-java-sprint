package sprint.JavaTasks;

public class ReverseLetter {
    public char reverseLetter(char char1) {
        int reverse = ('a' - (char1 - 'z')%26);
        return (char) reverse;
    }
}
