package sprint;

public class PalindromeChecker {
    public static boolean isPalindrome(String palindrome) {
        String revPalindrome = "";
        palindrome.replaceAll("[\\W_]+", "").toLowerCase();
        int strLength = palindrome.length();
            for (int i = (strLength - 1); i >=0; --i) {
                revPalindrome = revPalindrome + palindrome.charAt(i);
            }
        if (palindrome == revPalindrome) {
            return true;
        }
        if (palindrome != revPalindrome) {
            return false;
        }
        return !palindrome.isEmpty();
    }
}
