package sprint.JavaTasks;

public class RecursivePalindrome {
    public boolean isPalindrome(String str) {

        if (str == null) {
            return false;
        }

        if (str.isEmpty()) {
            return true;
        }

        str = str.replaceAll("[\\W_]+", "").toLowerCase();

        if (str.isEmpty()) {
            return true;
        }

        return isPalindromeHelper(str, 0, str.length() - 1);
    }

    private boolean isPalindromeHelper(String str, int start, int end) {

        if (start >= end) {
            return true;
        }

        if (str.charAt(start) != str.charAt(end)) {
            return false;
        }

        return isPalindromeHelper(str, start + 1, end - 1);
    }
}