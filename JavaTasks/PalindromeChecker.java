package sprint.JavaTasks;

public class PalindromeChecker {
    public static boolean isPalindrome(String palindrome) {
        String revPalindrome = "";
        palindrome = palindrome.replaceAll("[\\W_]+", "").toLowerCase();
        int strLength = palindrome.length();
            for (int i = (strLength - 1); i >= 0; --i) {
                revPalindrome = revPalindrome + palindrome.charAt(i);
            }
        if (palindrome.equals(revPalindrome)) {
            return true;
        }
        return false;
    }
}
