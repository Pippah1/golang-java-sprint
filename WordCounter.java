package sprint;

public class WordCounter {
    public int countWords(String sentence) {
        int wordCount = 0;
        for (int i = 0; i <= sentence.length(); i++) {
            if (Character.isLetter(i)) {
                wordCount += i;
            }
        }
        return wordCount;
    }
}
