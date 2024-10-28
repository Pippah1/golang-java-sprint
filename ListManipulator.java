package sprint;

import java.util.ArrayList;
import java.util.List;

public class ListManipulator {

    public List<String> manipulateList(List<String> list) {

        List<String> modList = new ArrayList<>();
        int listSize = modList.size();

        if (modList.isEmpty() == true) {
            modList.add("first");
        }

        if (modList.isEmpty() == false) {
            modList.remove(list.size() - 1);
            modList.add("The size of the list is " + listSize);

        }

        return modList;
    }

}
