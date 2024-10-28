package sprint;

import java.util.List;

public class ListManipulator {

    public List<String> manipulateList(List<String> list) {

        if (list.isEmpty()) {
            list.add("0");
        }

        else {
            int listSize = list.size();
            list.remove(listSize - 1);
            list.add("The size of the list is " + listSize);
            list.add("last");
            list.add(0, "first");
        }

        return list;
    }

}


