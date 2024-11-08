package sprint;

public class StringConcatenator {
    public String concatenate(String ... values) {
        StringBuilder str = new StringBuilder();
        str.append(values);
        return str.toString();
    }
}
