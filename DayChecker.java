package sprint;

import java.time.DayOfWeek;
import java.time.LocalDate;

public class DayChecker {
    public static String checkDayType(LocalDate theDate){
        DayOfWeek dayOfWeek = DayOfWeek.from(theDate);
        int value = dayOfWeek.getValue();

        switch (value) {
            case 6, 7:
                return "Weekend";

            case 1, 2, 4, 5:
                return "Weekday";
        
            default:
                return "Hump Day!";
        }
    }
}
