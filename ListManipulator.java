package sprint;

import java.util.List;

public class ListManipulator {

    public List<String> manipulateList(List<String> list) {

        int listSize = list.size();

        //if (list.isEmpty() == true) {
        //    list.add("" + listSize);
        //}

        if (list.isEmpty() == false) {
            
            list.removeLast();
            list.add("The size of the list is " + listSize);
            list.add("last");
            list.add(0, "first");
        }

        return list;
    }

}


