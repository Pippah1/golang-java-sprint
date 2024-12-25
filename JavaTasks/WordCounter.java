package sprint.JavaTasks;

public class WordCounter {
    public int countWords(String sentence) {
        int wordCount = 0;
        boolean inWord = false;

        for (int i = 0; i < sentence.length(); i++) {
            char currentChar = sentence.charAt(i);

            if (Character.isLetter(currentChar)) {
                if (!inWord) {
                    inWord = true;
                    wordCount++;
                }
            } else {
                inWord = false;
            }
        }

        return wordCount;
    }
}
