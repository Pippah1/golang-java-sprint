package sprint;

import java.util.List;
import java.util.Optional;

public class UsernameProcessor {
    public Optional<String> findFirstUsername(List<String> names) {
        return names.stream()
                    .findFirst()
                    .or(() -> Optional.of("Anonymous"));
    }
}
