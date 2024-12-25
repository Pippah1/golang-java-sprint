package sprint.JavaTasks;

import java.util.List;
import java.util.stream.Collectors;

public class EmailDomainExtractor {
    public List<String> extractDomains(List<String> emails) {
        List<String> result = emails.stream()
                                            .filter(email -> email.split("@").length == 2 && !email.split("@")[0].isEmpty())
                                            .map(email -> email.split("@")[1].toLowerCase())
                                            .distinct()
                                            .collect(Collectors.toList());
        return result;
    }
}