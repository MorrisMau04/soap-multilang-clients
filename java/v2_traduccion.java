// Uso: javac java/v2_traduccion.java && java v2_traduccion 10
public class v2_traduccion {
    public static void main(String[] args) {
        int num = args.length > 0 ? Integer.parseInt(args[0]) : 10;
        System.out.println("Traducción al español de " + num + " (usar Google Cloud Translate API)");
    }
}
