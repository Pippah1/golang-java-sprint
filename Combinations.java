package sprint;

import java.util.ArrayList;

public class Combinations {
    public ArrayList<String> combN(String[] args) {

        int n = args.length;

        if (n <= 0) {
            return new ArrayList<String>();
        }

        ArrayList<String> cars = new ArrayList<String>();


	    for (int i = 0; i <= 7; i++) {
	    	for (int j = i + 1; j <= 8; j++) {
	    		for (int k = j + 1; k <= 9; k++) {
                    cars.add(" + i , j, k + ") ;
	    		}
	    	}
    	}
        return cars;
    }
}
