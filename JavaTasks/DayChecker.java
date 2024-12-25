package sprint.JavaTasks;

import java.time.DayOfWeek;
import java.time.LocalDate;

public class DayChecker {
    public static String checkDayType(LocalDate theDate){
        DayOfWeek dayOfWeek = DayOfWeek.from(theDate);
        int value = dayOfWeek.getValue();

        switch (value) {
            case 7:
            case 6:
                return "Weekend";

            case 5:
            case 4:
            case 2:
            case 1:
                return "Weekday";
        
            default:
                return "Hump Day!";
        }
    }
}
