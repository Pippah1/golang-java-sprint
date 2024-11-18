package sprint;

import java.time.DayOfWeek;
import java.time.LocalDate;
import java.util.Arrays;

public class WeekendCalculator {
    public static long countWeekendDays(LocalDate from, LocalDate to) {

        if (from.isAfter(to)) {
            from = to;
            to = from;
        }


        return from.datesUntil(to.plusDays(1))
                                    .map(LocalDate::getDayOfWeek)
                                    .filter(day -> Arrays.asList(DayOfWeek.SATURDAY, DayOfWeek.SUNDAY).contains(day))
                                    .count();
    }
}
