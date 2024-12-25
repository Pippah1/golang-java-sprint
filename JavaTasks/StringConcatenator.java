package sprint.JavaTasks;

public class StringConcatenator {
    public String concatenate(String... values) {
        StringBuilder str = new StringBuilder();
        
        for (String value : values) {
            str.append(value);
        }

        return str.toString();
    }
}
