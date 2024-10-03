package hangman

func Error(echoue){ // sur le main il faut créé une boucle ou à chaque echec de lettre tu rajoute 1
	result := ""
	if echoue == 10 {
		result = "
		--------+
		    |   |
		    O   |
	       /|\  |
		    /\  |
		        |
		==============
		Perdu
		"
	}else if echoue == 9 {
		result = "
			--------+
				|   |
				O   |
			   /|\  |
				/   |
					|
			==============
			"
	}else if echoue == 8 {
		result = "
		--------+
			|   |
			O   |
		   /|\  |
			    |
				|
		==============
		"
	}else if echoue == 7 {
		result = "
		--------+
			|   |
			O   |
		   /|   |
			    |
				|
		==============
	"
	}else if echoue == 6 {
			result = "
		--------+
			|   |
			O   |
		    |   |
			    |
				|
		==============
	"
	}else if echoue == 5 {
		result = "
		--------+
			|   |
			O   |
		        |
			    |
				|
		==============
	"
	}else if echoue == 4 {
		result = "
		--------+
			|   |
			    |
		        |
		        |
				|
		==============
	"
	}else if echoue == 3 {
		result = "
		--------+
			    |
			    |
		        |
			    |
				|
		==============
	"
	}else if echoue == 2 {
		result = "
			    |
			    |
	   		    |
	  		    |
				|
		==============
	"
	}else if echoue == 1 {
		result = "
		==============
	"
	}else if == 0{
		result = "[Je suis trop fort]"
	}else{
		result = "error"
	}
	return result
}
