using Microsoft.Data.SqlClient;

var builder = WebApplication.CreateBuilder(args);

// Add services to the container.
// Learn more about configuring OpenAPI at https://aka.ms/aspnet/openapi
builder.Services.AddOpenApi();

var app = builder.Build();



app.MapPost("/replicate", async (HttpContext context) =>
{
    var data = await context.Request.ReadFromJsonAsync<InsertRequest>();

    var table = data.table;
    var record = data.record;

    var connectionString = "Server=.;Database=node_dotnet;Trusted_Connection=True;TrustServerCertificate=True;";
    using var conn = new SqlConnection(connectionString);
    await conn.OpenAsync();

    string columns = "";
    string values = "";

    int i = 0;
    foreach (var item in record)
    {
        if (i > 0)
        {
            columns += ", ";
            values += ", ";
        }

        columns += item.Key;
        values += $"'{item.Value}'";
        i++;
    }

    var query = $"INSERT INTO {table} ({columns}) VALUES ({values})";

    Console.WriteLine("Executing:", query);

    var cmd = new SqlCommand(query, conn);
    await cmd.ExecuteNonQueryAsync();

    return Results.Ok("Inserted in .NET DB");
});

app.MapPost("/replicate-create", async (HttpContext context) =>
{
    var data = await context.Request.ReadFromJsonAsync<CreateTableRequest>();

    string tableName = data.name;
    var columns = data.columns;

    var connectionString = "Server=.;Database=node_dotnet;Trusted_Connection=True;TrustServerCertificate=True;";
    using var conn = new SqlConnection(connectionString);
    await conn.OpenAsync();

    string cols = "";
    for (int i = 0; i < columns.Count; i++)
    {
        if (i > 0) cols += ", ";
        cols += $"{columns[i]} NVARCHAR(100)";
    }

    var query = $"CREATE TABLE {tableName} ({cols})";

    Console.WriteLine("Executing:", query);

    var cmd = new SqlCommand(query, conn);
    await cmd.ExecuteNonQueryAsync();

    return Results.Ok("Created in DB");
});

app.MapGet("/select", async (HttpContext context) =>
{
    var table = context.Request.Query["table"].ToString();

    if (string.IsNullOrEmpty(table))
        return Results.BadRequest("Table name required");

    var connectionString = "Server=.;Database=node_dotnet;Trusted_Connection=True;TrustServerCertificate=True;";
    using var conn = new SqlConnection(connectionString);
    await conn.OpenAsync();

    var query = $"SELECT * FROM {table}";
    var cmd = new SqlCommand(query, conn);

    var reader = await cmd.ExecuteReaderAsync();

    var result = new List<Dictionary<string, object>>();

    while (await reader.ReadAsync())
    {
        var row = new Dictionary<string, object>();

        for (int i = 0; i < reader.FieldCount; i++)
        {
            row[reader.GetName(i)] = reader.GetValue(i);
        }

        result.Add(row);
    }

    return Results.Ok(result);
});

app.Run();


class CreateTableRequest
{
    public string name { get; set; }
    public List<string> columns { get; set; }
}

class InsertRequest
{
    public string table { get; set; }
    public Dictionary<string, string> record { get; set; }
}