#!/usr/bin/perl
# Uso: perl perl/v1_consumo_directo.pl 10
# Dependencia: cpan install SOAP::WSDL

use strict;
use warnings;
use SOAP::WSDL;
my $num = $ARGV[0] // 10;
my $client = SOAP::WSDL->new(wsdl => 'https://www.dataaccess.com/webservicesserver/NumberConversion.wso?WSDL');
my $result = $client->call('NumberToWords', { ubiNum => $num });
print $result->get_result() . "\n";