// Uso: javac java/v1_consumo_directo.java && java v1_consumo_directo 10
import javax.xml.namespace.QName;
import javax.xml.ws.Service;
import java.net.URL;

public class v1_consumo_directo {
    public static void main(String[] args) throws Exception {
        int num = args.length > 0 ? Integer.parseInt(args[0]) : 10;
        URL wsdl = new URL("https://www.dataaccess.com/webservicesserver/NumberConversion.wso?WSDL");
        QName qname = new QName("http://www.dataaccess.com/webservicesserver/", "NumberConversion");
        Service service = Service.create(wsdl, qname);
        System.out.println("Resultado SOAP para " + num + " (usar JAX-WS)");
    }
}
