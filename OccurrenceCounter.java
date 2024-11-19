package sprint;

public class OccurrenceCounter {
    public Integer countOccurrences(Integer[] arr, Integer element, Integer index) {

        if (index == arr.length) {
            return 0;
        }

        int count = (arr[index].equals(element)) ? 1 : 0;

        return count + countOccurrences(arr, element, index + 1);
    }
}