package sprint.JavaTasks;

public class ArrayFilter {
    public int[][] filterBySum(int[][] dimensional, int value) {

        int count = 0;

        for (int[] subarray : dimensional) {
            int sum = 0;
            
            for (int num : subarray) {
                sum += num;
            }
            if (value <= sum) {
                count++;
            }
        }

        int[][] result = new int[count][];
        int index = 0;

        for (int[] subarray : dimensional) {
            int sum = 0;
            for(int num : subarray) {
                sum += num;
            }
            if (value <= sum) {
                result[index++] = subarray;
            }
        }
        return result;
    }
}
