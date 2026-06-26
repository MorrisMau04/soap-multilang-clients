<?php
// v3_nativo.php
// Uso: php -S localhost:8000
// URL: http://localhost:8000/php/v3_nativo.php?n=10

$formateador = new NumberFormatter("es", NumberFormatter::SPELLOUT);
$res = $formateador->format($_GET['n']);
echo $res;
?>
