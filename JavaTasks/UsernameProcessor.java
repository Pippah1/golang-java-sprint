package sprint.JavaTasks;

import java.util.List;
import java.util.Optional;


public class UsernameProcessor {
    public String findFirstUsername(List<String> userNames) {
        Optional<String> FirstUsername = userNames.stream()
                                            .findFirst();
        return FirstUsername.orElse("Anonymous");                              
    }
}
