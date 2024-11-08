package sprint;

public class StringConcatenator {
    public String concatenate(String... values) {
        StringBuilder str = new StringBuilder();
        str.append(values);
        String result = "";
        result += str.toString();
        return result;
    }
}
