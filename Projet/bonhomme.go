package hangman

func Bonhomme(PointM){ // sur le main il faut créé une boucle ou à chaque echec de lettre tu rajoute 1
	result := ""
	if PointM == 0 {
		result = "
	  	  --------+  
 			  |   |  
			  O   |  
			 /|\  |  
			 / \  |  
		    	  |  
		==============
		Perdu
		"
	}else if PointM == 1 {
		result = "
			--------+
				|   |
				O   |
			   /|\  |
			   /   |
					|
			==============
			"
	}else if PointM == 2 {
		result = "
		--------+
			|   |
			O   |
		   /|\  |
			    |
				|
		==============
		"
	}else if PointM == 3 {
		result = "
		--------+
			|   |
			O   |
		   /|   |
			    |
				|
		==============
	"
	}else if PointM == 4 {
			result = "
		--------+
			|   |
			O   |
		    |   |
			    |
				|
		==============
	"
	}else if PointM == 5 {
		result = "
		--------+
			|   |
			O   |
		        |
			    |
				|
		==============
	"
	}else if PointM == 6 {
		result = "
		--------+
			|   |
			    |
		        |
		        |
				|
		==============
	"
	}else if PointM == 7 {
		result = "
		--------+
			    |
			    |
		        |
			    |
				|
		==============
	"
	}else if PointM == 8 {
		result = "
			    |
			    |
	   		    |
	  		    |
				|
		==============
	"
	}else if PointM == 9 {
		result = "
		==============
	"
	}else if PointM == 10{
		result = "[Je suis trop fort]"
	}else if PointM == 777 {
		result = "Victoire"
	}else{
		result = "error"
	}
	return result
}
