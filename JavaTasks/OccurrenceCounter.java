package sprint.JavaTasks;

public class OccurrenceCounter {
    public Integer countOccurrences(int[] arr, Integer element, Integer index) {

        if (arr == null) {
            return 0;
        }

        if (index == arr.length) {
            return 0;
        }

        if (index < 0) {
            return 0;
        }

        int count = (arr[index] == (element)) ? 1 : 0;

        return count + countOccurrences(arr, element, index + 1);
    }
}