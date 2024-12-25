package sprint.JavaTasks;

import java.util.ArrayList;

public class ArrayModifier {
    public static ArrayList<Double> removeElementsBetween(ArrayList<Double> list, int index1, int index2) {

        int n = list.size();

        if (index1 < 0) {
            index1 = 0;  
        } else if (index1 > n) {
            index1 = n;
        }

        if (index2 < 0) {
            index2 = 0;
        } else if (index2 > n) {
            index2 = n;
        }

        if (index1 > index2) {
            int start = index1;
            index1 = index2;
            index2 = start;
        }

        for (int i = index1; i < index2; i++) {
            list.remove(index1);
        }
        
        return list;
    }
}